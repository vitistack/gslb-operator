package events

import (
	"time"

	"github.com/vitistack/gslb-operator/pkg/events"
	"github.com/vitistack/gslb-operator/pkg/models/spoofs"
)

// dnsdist:spoof:create_failed
type DNSDistSpoofCreateFailedEvent struct {
	Server string       `json:"server"`
	View   string       `json:"view"`
	Spoof  spoofs.Spoof `json:"spoof"`
	Reason string       `json:"reason"`
}

func (e DNSDistSpoofCreateFailedEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View).
		With(LabelMemberOf, e.Spoof.FQDN)
}

// dnsdist:spoof:delete_failed
type DNSDistSpoofDeleteFailedEvent struct {
	Server string `json:"server"`
	View   string `json:"view"`
	UUID   string `json:"uuid"`
	FQDN   string `json:"fqdn,omitempty"`
	Reason string `json:"reason"`
}

func (e DNSDistSpoofDeleteFailedEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View).
		With(LabelMemberOf, e.FQDN) // left out when FQDN is unknown
}

// dnsdist:sync:failed
type DNSDistSyncFailedEvent struct {
	Server string `json:"server,omitempty"` // empty when the desired-state hash failed
	View   string `json:"view"`
	Stage  string `json:"stage"` // "desired_hash" | "server_hash" | "reconcile"
	Reason string `json:"reason"`
}

func (e DNSDistSyncFailedEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View)
}

// dnsdist:sync:out-of-sync
type DNSDistOutOfSyncEvent struct {
	Server      string `json:"server"`
	View        string `json:"view"`
	DesiredHash string `json:"desiredHash"`
	ActualHash  string `json:"actualHash"`
}

func (e DNSDistOutOfSyncEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View)
}

// dnsdist:sync:reconciled
type DNSDistReconciledEvent struct {
	Server   string        `json:"server"`
	View     string        `json:"view"`
	ToDelete int           `json:"toDelete"`
	Deleted  int           `json:"deleted"`
	ToCreate int           `json:"toCreate"`
	Created  int           `json:"created"`
	Duration time.Duration `json:"duration"`
}

func (e DNSDistReconciledEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View)
}

// dnsdist:server:down
type DNSDistServerDownEvent struct {
	Server string `json:"server"`
	View   string `json:"view"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Reason string `json:"reason"`
}

func (e DNSDistServerDownEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View)
}

// dnsdist:server:up
type DNSDistServerUpEvent struct {
	Server  string        `json:"server"`
	View    string        `json:"view"`
	DownFor time.Duration `json:"downFor"`
}

func (e DNSDistServerUpEvent) Labels() events.Labels {
	return events.Labels{}.
		With(LabelServer, e.Server).
		With(LabelView, e.View)
}
