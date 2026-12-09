package manager

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/vitistack/gslb-operator/internal/config"
	"github.com/vitistack/gslb-operator/internal/dns/update"
	"github.com/vitistack/gslb-operator/internal/model"
	"github.com/vitistack/gslb-operator/internal/service"
	"github.com/vitistack/gslb-operator/internal/utils/ip"
	"github.com/vitistack/gslb-operator/internal/utils/timesutil"
)

var localhostAddr = netip.MustParseAddr("127.0.0.1")

var genericGSLBConfig = model.GSLBConfig{
	ServiceID:  "123-test-456",
	MemberOf:   "example.com",
	Fqdn:       "test.example.com",
	Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
	Port:       "80",
	Datacenter: "dc1",
	Views:      []string{config.DNS().DefaultView()},
	Interval:   timesutil.Duration(30 * time.Second),
	Priority:   1,
	CheckType:  "TCP-FULL",
}

func TestNewManager(t *testing.T) {
	manager := NewManager(
		WithMinRunningWorkers(5),
		WithNonBlockingBufferSize(6),
	)

	if manager == nil {
		t.Fatal("NewManager returned nil")
	}

	if manager.scheduledServices == nil {
		t.Error("servicesHealthCheck map not initialized")
	}

	if manager.schedulers == nil {
		t.Error("schedulers map not initialized")
	}

	if manager.pool.NumWorkers() != 0 {
		t.Error("pool should not have workers before Start()")
	}
}

func TestRegister(t *testing.T) {
	manager := NewManager(
		WithMinRunningWorkers(2),
		WithNonBlockingBufferSize(10),
	)

	svc, _ := manager.RegisterService(genericGSLBConfig)

	manager.mutex.RLock()
	services, ok := manager.scheduledServices[svc.ScheduledInterval]
	manager.mutex.RUnlock()

	if !ok {
		t.Error("service interval not found in health check map")
	}

	if len(services) == 0 {
		t.Error("expected registered service but got 0")
	}

	if services[0] != svc {
		t.Error("registered service is not the same as expected")
	}
}

func TestStartAndStop(t *testing.T) {
	manager := NewManager(
		WithMinRunningWorkers(2),
		WithNonBlockingBufferSize(10),
	)

	manager.RegisterService(genericGSLBConfig)

	ctx, cancel := context.WithCancel(context.Background())
	manager.Start(ctx)

	// Give it a moment to start
	time.Sleep(100 * time.Millisecond)

	if manager.pool.NumWorkers() < 2 {
		t.Errorf("expected at least 2 workers, got %d", manager.pool.NumWorkers())
	}
	cancel()
	manager.Stop()

	// Give it a moment to stop
	time.Sleep(100 * time.Millisecond)

	// Pool should be stopped
	if manager.pool.NumWorkers() != 0 {
		t.Errorf("expected 0 workers after stop, got %d", manager.pool.NumWorkers())
	}
}

func TestServicesManager_updateService(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		old  model.GSLBConfig
		new  model.GSLBConfig
	}{
		{
			name: "no-change",
			old:  genericGSLBConfig,
			new:  genericGSLBConfig,
		},
		{
			name: "update-priority",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.com",
				Fqdn:       "test.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc1",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   2,
				CheckType:  "TCP-FULL",
			},
		},
		{
			name: "update-dc",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.com",
				Fqdn:       "test.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc2",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   1,
				CheckType:  "TCP-FULL",
			},
		},
		{
			name: "update-ip",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.com",
				Fqdn:       "test.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc1",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   1,
				CheckType:  "TCP-FULL",
			},
		},
		{
			name: "update-check-type",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.com",
				Fqdn:       "test.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc1",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   1,
				CheckType:  "TCP-HALF",
			},
		},
		{
			name: "update-member-of",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.example.com",
				Fqdn:       "test.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc1",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   1,
				CheckType:  "TCP-FULL",
			},
		},
		{
			name: "update-fqdn",
			old:  genericGSLBConfig,
			new: model.GSLBConfig{
				ServiceID:  "123-test-456",
				MemberOf:   "example.com",
				Fqdn:       "testing.example.com",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "dc1",
				Views:      []string{config.DNS().DefaultView()},
				Interval:   timesutil.Duration(30 * time.Second),
				Priority:   1,
				CheckType:  "TCP-FULL",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewManager(WithDryRun(true))
			ctx, cancel := context.WithCancel(context.Background())
			sm.Start(ctx)

			defer func() {
				cancel()
				sm.Stop()
			}()

			old, err := sm.RegisterService(tt.old)
			if err != nil {
				t.Fatalf("could not create service during testing: %s", err.Error())
			}

			new, err := service.NewServiceFromGSLBConfig(tt.new, service.WithDryRunChecks(true))
			if err != nil {
				t.Fatalf("could not create service during testing: %s", err.Error())
			}
			sm.updateService(old, tt.new)

			if old.ConfigChanged(tt.new) {
				t.Fatalf("still pending config changes after update, old: %v, new: %v", old.GSLBConfig(), new.GSLBConfig())
			}

			_, interval, svc := sm.scheduledServices.Search(old.GetID())
			if interval != new.GetDefaultInterval() {
				t.Fatalf("the service was not located at its correct interval, expected: %s but got: %s", new.GetDefaultInterval(), interval)
			}

			//if ok := sm.serviceGroups[old.MemberOf].memberExists(old); !ok {
			//	t.Fatalf("service does not exist in expected service group, expected: %s", old.MemberOf)
			//}

			if svc != old {
				t.Fatal("scheduled service changed pointer after update")
			}
		})
	}
}

func TestServicesManager_healthChangeAfterRemoval(t *testing.T) {
	sm := NewManager(WithDryRun(true))
	t.Cleanup(sm.Stop)
	sm.DNSCreate = func(...update.Record) error { return nil }
	sm.DNSDelete = func(string, ...string) error { return nil }

	preferredCfg := genericGSLBConfig
	preferredCfg.ServiceID = "preferred"
	preferredCfg.Interval = timesutil.Duration(5 * time.Second)
	preferredCfg.FailureThreshold = 1

	fallbackCfg := preferredCfg
	fallbackCfg.ServiceID = "fallback"
	fallbackCfg.Priority = 2

	preferred, err := sm.RegisterService(preferredCfg)
	if err != nil {
		t.Fatalf("failed to register preferred: %s", err)
	}
	fallback, err := sm.RegisterService(fallbackCfg)
	if err != nil {
		t.Fatalf("failed to register fallback: %s", err)
	}

	// capture events instead of sending them to the (unstarted) handler, so delivery order is controlled
	var queued []*service.HealthChangeEvent
	for _, svc := range []*service.Service{preferred, fallback} {
		svc.SetHealthChangeCallback(func(e *service.HealthChangeEvent) { queued = append(queued, e) })
		svc.SetFailureCountCallback(func(*model.GSLBService) {})
	}

	// fallback becomes active, demoting the preferred member onto the fallback's slower interval
	fallback.OnSuccess()
	sm.ServiceHealthChangeCallback(queued[0])
	slowInterval := preferred.ScheduledInterval
	if slowInterval <= preferred.GetBaseInterval() {
		t.Fatalf("expected preferred on a slower interval than %s, got %s", preferred.GetBaseInterval(), slowInterval)
	}

	// preferred recovers, but its event is still queued when it gets removed
	preferred.OnSuccess()
	recovered := queued[1]
	if err := sm.RemoveService(preferred.GetID()); err != nil {
		t.Fatalf("failed to remove preferred: %s", err)
	}
	if _, ok := sm.schedulers[slowInterval]; ok {
		t.Fatalf("expected scheduler for %s to be deleted with its last service", slowInterval)
	}

	sm.ServiceHealthChangeCallback(recovered) // panicked on the deleted scheduler before the fix

	if active := sm.GetActiveForMemberOf(preferredCfg.MemberOf); active != fallback {
		t.Errorf("expected fallback to remain active, got %v", active)
	}
	persisted, err := sm.svcGroupRepo.Read(preferredCfg.MemberOf)
	if err != nil {
		t.Fatalf("failed to read persisted group: %s", err)
	}
	if _, ok := persisted.Members[preferred.GetID()]; ok {
		t.Error("removed member was re-persisted by its stale health-change event")
	}
}

func TestServicesManager_moveServiceToInterval(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		config      model.GSLBConfig
		newInterval timesutil.Duration
		shouldExist bool
	}{
		{
			name:        "change-to-non-existing-interval",
			config:      genericGSLBConfig,
			newInterval: timesutil.FromDuration(time.Second),
		},
		{
			name:        "change-to-existing-interval",
			config:      genericGSLBConfig,
			newInterval: timesutil.FromDuration(time.Second),
			shouldExist: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sm := NewManager(WithDryRun(true))

			ctx, cancel := context.WithCancel(context.Background())
			sm.Start(ctx)

			defer func() {
				cancel()
				sm.Stop()
			}()

			svc, _ := sm.RegisterService(tt.config)

			if tt.shouldExist {
				sm.newScheduler(tt.newInterval)
			}
			sm.moveServiceToInterval(svc, tt.newInterval)

			_, interval, _ := sm.scheduledServices.Search(svc.GetID())
			if interval != tt.newInterval {
				t.Errorf("expected new interval: %s but got: %s", tt.newInterval.String(), interval.String())
			}

			_, ok := sm.schedulers[tt.newInterval]
			if !ok {
				t.Error("scheduler on new interval does not exist")
			}
		})
	}
}
