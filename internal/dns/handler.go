package dns

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"codeberg.org/miekg/dns"
	"github.com/vitistack/gslb-operator/internal/config"
	"github.com/vitistack/gslb-operator/internal/dns/update"
	"github.com/vitistack/gslb-operator/internal/manager"
	model "github.com/vitistack/gslb-operator/pkg/models/service"
	domainEvents "github.com/vitistack/gslb-operator/pkg/models/events"
	"github.com/vitistack/gslb-operator/internal/service"
	"github.com/vitistack/gslb-operator/pkg/auth/authc"
	"github.com/vitistack/gslb-operator/pkg/bslog"
	"github.com/vitistack/gslb-operator/pkg/events"
)

type OwnershipClaimer interface {
	Materialize(ctx context.Context, claims map[string][]string) error
}

type ClientIDFunc func(recordName string) (clientId string, ok bool)

// Handles/Orchestrates DNS related things
type Handler struct {
	fetcher       *ZoneFetcher // fetch GSLB config from dns
	svcManager    *manager.ServicesManager
	updater       update.Updater
	knownServices map[string]struct{} // service.ID: makes it easier to look up using map, but dont need a real value!
	knownClients  map[string]struct{}
	claimer       OwnershipClaimer
	clientID      ClientIDFunc
	stop          chan struct{}
	cancel        func() // cancels context
	wg            sync.WaitGroup
}

func NewHandler(fetcher *ZoneFetcher, mgr *manager.ServicesManager, updater update.Updater, registry *authc.Registry) *Handler {
	ownershipClaimer := authc.NewAttributeMaterializer(
		registry,
		"",
		"memberOf",
		func(zone, memberOf string) bool {
			return true /*return memberOf == zone || strings.HasSuffix(memberOf, "."+zone) */
		},
	)

	return &Handler{
		fetcher:       fetcher,
		svcManager:    mgr,
		updater:       updater,
		knownServices: make(map[string]struct{}),
		knownClients:  make(map[string]struct{}),
		claimer:       ownershipClaimer,
		clientID:      clientIDFromRecord,
		stop:          make(chan struct{}),
		wg:            sync.WaitGroup{},
	}
}

// clientIDFromRecord derives the enrollment key from a record's owner name,
// whose leftmost label is the client_id-namespace.
func clientIDFromRecord(recordName string) (string, bool) {
	name, _, _ := strings.Cut(recordName, ".")
	_, name, ok := strings.Cut(name, "-")
	return name, ok && name != ""
}

func (h *Handler) Start(ctx context.Context, cancel func()) {
	h.cancel = func() {
		cancel() // context cancellation
		close(h.stop)
	}

	h.svcManager.DNSCreate = h.updater.Create
	h.svcManager.DNSDelete = h.updater.Delete

	h.svcManager.Start(ctx)

	zoneBatches, pollErrors := h.fetcher.StartAutoPoll(ctx)
	h.wg.Go(func() {
		h.handleZoneUpdates(ctx, zoneBatches, pollErrors)
	})
}

func (h *Handler) Stop(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		h.cancel() // cancel zone-updates
		h.wg.Wait()
		h.svcManager.Stop()
		close(done)
	}()

	select {
	case <-done:
		bslog.Debug("successfully stopped DNS - Handler")
	case <-ctx.Done():
		bslog.Error("timed out during stop sequence", slog.String("reason", ctx.Err().Error()))
	}
}

func (h *Handler) Create(rec update.Record) error          { return h.updater.Create(rec) }
func (h *Handler) Delete(id string, views ...string) error { return h.updater.Delete(id, views...) }

func (h *Handler) handleZoneUpdates(ctx context.Context, zone <-chan []dns.RR, pollErrors <-chan error) {
	for initialized := false; !initialized; {
		select {
		case records, ok := <-zone:
			if !ok {
				return
			}

			h.claimOwnership(ctx, records)

			h.bulkHandleRecords(records)
			h.updater.Synchronize(ctx)
			initialized = true

		case err, ok := <-pollErrors:
			if !ok {
				return
			}
			bslog.Error("zone transfer did not succeed", slog.String("reason", err.Error()))

		case <-h.stop:
			bslog.Debug("no longer handling zone transfers")
			return
		}
	}

	for {
		select {
		case records, ok := <-zone:
			if !ok { // chan is closed
				return
			}

			h.claimOwnership(ctx, records)

			servicesInBatch := make(map[string]struct{}, 0)
			for _, record := range records { // registers every service in the current batch
				svc := h.handleRecord(record)
				if svc != nil {
					servicesInBatch[svc.GetID()] = struct{}{}
				}
			}

			for key := range h.knownServices { // remove any services that dont exist in the current batch
				if _, exists := servicesInBatch[key]; !exists && !h.configRecordExist(key) {
					bslog.Info("service no longer exists in GSLB - config zone", slog.String("action", "removing"), slog.String("serviceID", key))
					err := h.svcManager.RemoveService(key)
					if err != nil {
						bslog.Error("failed to remove service", slog.Any("serviceID", key), slog.String("reason", err.Error()))
					}
				}
			}

			h.knownServices = servicesInBatch

		case err, ok := <-pollErrors:
			if !ok {
				return
			}
			bslog.Error("zone transfer did not succeed", slog.String("reason", err.Error()))

		case <-h.stop:
			bslog.Debug("no longer handling zone transfers")
			return
		}
	}
}

func (h *Handler) bulkHandleRecords(records []dns.RR) {
	configs := make([]model.GSLBConfig, 0)
	for _, record := range records {
		txt, ok := record.(*dns.TXT)
		if !ok {
			continue
		}

		rawData := strings.Join(txt.Txt, "")
		data := strings.ReplaceAll(rawData, "\\", "")
		gslbConfig := model.GSLBConfig{
			FailureThreshold: service.DEFAULT_FAILURE_THRESHOLD,
			Views:            []string{config.DNS().DefaultView()},
		}

		if err := json.NewDecoder(strings.NewReader(data)).Decode(&gslbConfig); err != nil {
			bslog.Error("failed to parse GSLB config", slog.String("reason", err.Error()))
			continue
		}

		configs = append(configs, gslbConfig)
		h.knownServices[gslbConfig.ServiceID] = struct{}{}
	}

	h.svcManager.ColdStart(configs)
}

func (h *Handler) handleRecord(record dns.RR) *service.Service {
	txt, ok := record.(*dns.TXT)
	if !ok {
		return nil
	}

	rawData := strings.Join(txt.Txt, "")
	data := strings.ReplaceAll(rawData, "\\", "")
	svcConfig := model.GSLBConfig{
		FailureThreshold: service.DEFAULT_FAILURE_THRESHOLD,
		Views:            []string{config.DNS().DefaultView()},
	}

	err := json.NewDecoder(strings.NewReader(data)).Decode(&svcConfig)
	if err != nil {
		bslog.Error("failed to parse GSLB entry", slog.String("reason", err.Error()))
		return nil
	}

	bslog.Debug("registering new GSLB - config", slog.Any("config", svcConfig))
	svc, err := h.svcManager.RegisterService(svcConfig)
	if err != nil {
		bslog.Error("could not register service", slog.String("reason", err.Error()))
		return nil
	}

	return svc
}

// claimOwnership materializes each client's owned memberOf from its claimed
// value in the config zone, gated by the client's authorized attributes.
// Clients known from a prior snapshot but absent here (record removed,
// reassigned, or the zone went empty) have their grant explicitly cleared
// rather than left stale.
func (h *Handler) claimOwnership(ctx context.Context, records []dns.RR) {
	if h.claimer == nil || h.clientID == nil {
		return
	}

	claims := make(map[string][]string)
	for _, record := range records {
		txt, ok := record.(*dns.TXT)
		if !ok {
			continue
		}

		clientID, ok := h.clientID(txt.Hdr.Name)
		if !ok {
			continue
		}

		if _, exists := claims[clientID]; !exists {
			claims[clientID] = []string{} // mark present in this snapshot even without a MemberOf claim
		}

		rawData := strings.Join(txt.Txt, "")
		data := strings.ReplaceAll(rawData, "\\", "")
		cfg := model.GSLBConfig{}
		if err := json.NewDecoder(strings.NewReader(data)).Decode(&cfg); err != nil {
			continue
		}

		if cfg.MemberOf == "" {
			continue
		}

		claims[clientID] = append(claims[clientID], cfg.MemberOf)
	}

	for clientID := range h.knownClients { // reconcile: clear ownership for clients no longer present
		if _, present := claims[clientID]; !present {
			claims[clientID] = nil
		}
	}

	if len(claims) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second*5)
	defer cancel()
	if err := h.claimer.Materialize(ctx, claims); err != nil {
		bslog.Error("failed to materialize ownership claims", slog.String("reason", err.Error()))
	}

	knownClients := make(map[string]struct{}, len(claims))
	for clientID := range claims {
		knownClients[clientID] = struct{}{}
	}
	h.knownClients = knownClients
}

func (h *Handler) configRecordExist(name string) bool {
	recordName := fmt.Sprintf("%s.%s", name, config.GSLB().Zone())
	server := h.fetcher.Server

	msg := dns.NewMsg(recordName, dns.TypeTXT)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, _, err := dns.NewClient().Exchange(ctx, msg, "udp", server)
	if err != nil {
		bslog.Warn("failed to query config record",
			slog.String("record", recordName),
			slog.String("server", server),
			slog.String("error", err.Error()),
		)
		return false
	}

	bslog.Debug("queried config record",
		slog.String("record", recordName),
		slog.String("server", server),
		slog.Int("answer_count", len(resp.Answer)),
	)

	exists := len(resp.Answer) > 0
	if exists {
		events.Emit(&events.Event{
			Type: domainEvents.EventTypeDNSZoneTransferError,
			Payload: domainEvents.DNSZoneTransferErrorEvent{
				Server:    server,
				Zone:      config.GSLB().Zone(),
				Record:    recordName,
				ServiceID: name,
				Reason:    "record missing from AXFR but present on direct query",
			},
			ID:        events.ID(domainEvents.EventTypeDNSZoneTransferError, name),
			Timestamp: time.Now(),
		})
	}

	return len(resp.Answer) > 0
}
