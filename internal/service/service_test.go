package service

import (
	"errors"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/vitistack/gslb-operator/internal/checks"
	"github.com/vitistack/gslb-operator/internal/config"
	model "github.com/vitistack/gslb-operator/pkg/models/service"
	"github.com/vitistack/gslb-operator/internal/utils/ip"
	"github.com/vitistack/gslb-operator/internal/utils/timesutil"
)

type Test struct {
	Name            string
	InputService    Service
	ExpectedHealthy bool
	FailureCount    int
}

func TestCalculateInterval(t *testing.T) {
	interval := CalculateInterval(1, timesutil.FromDuration(time.Second*5))
	if interval != timesutil.Duration(checks.MIN_CHECK_INTERVAL) {
		t.Errorf("expected %v, but got: %v", checks.MIN_CHECK_INTERVAL.String(), interval.String())
	}

	interval = CalculateInterval(0, timesutil.FromDuration(time.Second*5))
	if interval != timesutil.Duration(checks.MIN_CHECK_INTERVAL) {
		t.Errorf("expected %v, but got: %v", checks.MIN_CHECK_INTERVAL.String(), interval.String())
	}

	interval = CalculateInterval(2, timesutil.FromDuration(time.Second*5))
	if interval != timesutil.FromDuration(checks.MIN_CHECK_INTERVAL*3) {
		t.Errorf("expected %v, but got: %v", (checks.MIN_CHECK_INTERVAL * 3).String(), interval.String())
	}

	interval = CalculateInterval(3, timesutil.FromDuration(time.Second*5))
	if interval != timesutil.FromDuration(checks.MIN_CHECK_INTERVAL*9) {
		t.Errorf("expected %v, but got: %v", (checks.MIN_CHECK_INTERVAL * 9).String(), interval.String())
	}

	interval = CalculateInterval(10, timesutil.FromDuration(time.Second*5))
	if interval != timesutil.FromDuration(checks.MAX_CHECK_INTERVAL) {
		t.Errorf("expected %v, but got: %v", checks.MAX_CHECK_INTERVAL.String(), interval.String())
	}
}

func TestOnSuccess(t *testing.T) {
	svc0 := Service{
		mu: &sync.Mutex{},
		failureCount: 0,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            false,
	}
	svc1 := Service{
		mu: &sync.Mutex{},
		failureCount: 1,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            false,
	}
	svc2 := Service{
		mu: &sync.Mutex{},
		failureCount: 2,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            false,
	}
	svc3 := Service{
		mu: &sync.Mutex{},
		failureCount: 3,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            false,
	}
	svc4 := Service{
		mu: &sync.Mutex{},
		failureCount: 0,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            true,
	}

	tests := []Test{
		{
			Name:            "failure-count-on-0-unHealthy",
			InputService:    svc0,
			ExpectedHealthy: true,
			FailureCount:    0,
		},
		{
			Name:            "failure-count-on-1-unHealthy",
			InputService:    svc1,
			ExpectedHealthy: true,
			FailureCount:    1,
		},
		{
			Name:            "failure-count-on-2-unHealthy",
			InputService:    svc2,
			ExpectedHealthy: false,
			FailureCount:    2,
		},
		{
			Name:            "failure-count-on-3-unHealthy",
			InputService:    svc3,
			ExpectedHealthy: false,
			FailureCount:    3,
		},
		{
			Name:            "failure-count-on-0-healthy",
			InputService:    svc4,
			ExpectedHealthy: true,
			FailureCount:    0,
		},
	}
	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			test.InputService.OnSuccess()
			if test.InputService.IsHealthy() != test.ExpectedHealthy {
				t.Errorf("Expected health: %v, but got: %v. With failureCount set to: %v before OnSuccess()", test.ExpectedHealthy, test.InputService.IsHealthy(), test.InputService.failureCount+1)
			}
		})
	}

	svc0.isHealthy = true
	for range svc0.failureThreshold - 1 {
		svc0.OnFailure(errors.New("test error"))
	}
	svc0.OnSuccess()

	if !svc0.isHealthy {
		t.Errorf("Expected health: %v, but got: %v. After 2x OnFailure before OnSuccess()", true, svc0.IsHealthy())
	}

	for range svc0.failureThreshold {
		svc0.OnFailure(errors.New("test error"))
	}
	svc0.OnSuccess()

	if svc0.isHealthy {
		t.Fatalf("Expected health: %v, but got: %v. After 3x OnFailure before OnSuccess()", false, svc0.IsHealthy())
	}
}

func TestOnFailure(t *testing.T) {
	svc0 := Service{
		mu: &sync.Mutex{},
		failureCount: 0,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            true,
	}
	svc1 := Service{
		mu: &sync.Mutex{},
		failureCount: 1,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            true,
	}
	svc2 := Service{
		mu: &sync.Mutex{},
		failureCount: 2,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            true,
	}
	svc3 := Service{
		mu: &sync.Mutex{},
		failureCount: 3,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            true,
	}
	svc4 := Service{
		mu: &sync.Mutex{},
		failureCount: 0,
		onHealthChange: func(event *HealthChangeEvent) {

		},
		onFailureCountUpdate: func(g *model.GSLBService) {},
		failureThreshold:     3,
		isHealthy:            false,
	}

	tests := []Test{
		{
			Name:            "failure-count-on-0-Healthy",
			InputService:    svc0,
			ExpectedHealthy: true,
			FailureCount:    0,
		},
		{
			Name:            "failure-count-on-1-Healthy",
			InputService:    svc1,
			ExpectedHealthy: true,
			FailureCount:    1,
		},
		{
			Name:            "failure-count-on-2-Healthy",
			InputService:    svc2,
			ExpectedHealthy: false,
			FailureCount:    2,
		},
		{
			Name:            "failure-count-on-3-Healthy",
			InputService:    svc3,
			ExpectedHealthy: false,
			FailureCount:    3,
		},
		{
			Name:            "failure-count-on-0-unHealthy",
			InputService:    svc4,
			ExpectedHealthy: false,
			FailureCount:    0,
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			test.InputService.OnFailure(errors.New("test"))
			if test.InputService.IsHealthy() != test.ExpectedHealthy {
				t.Errorf("Expected health: %v, but got: %v. With failureCount set to: %v before OnFailure()", test.ExpectedHealthy, test.InputService.IsHealthy(), test.FailureCount)
			}
		})
	}

	svc0.isHealthy = false
	svc0.failureCount = 3
	for range svc0.failureThreshold - 1 {
		svc0.OnSuccess()
	}
	svc0.OnFailure(errors.New("test"))

	if svc0.isHealthy {
		t.Errorf("Expected health: %v, but got: %v. After 2x OnSuccess() before OnFailure()", false, svc0.IsHealthy())
	}

	for range svc0.failureThreshold {
		svc0.OnSuccess()
	}
	svc0.OnFailure(errors.New("test"))

	if !svc0.isHealthy {
		t.Fatalf("Expected health: %v, but got: %v. After 3x OnSuccess() before OnFailure()", true, svc0.IsHealthy())
	}
}

func TestService_GetBaseInterval(t *testing.T) {
	localhostAddr := netip.MustParseAddr("127.0.0.1")
	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		config model.GSLBConfig
		dryRun bool
		want   timesutil.Duration
	}{
		{
			name: "baseinterval-5-priority-1",
			config: model.GSLBConfig{
				ServiceID:  "123",
				Fqdn:       "test.nhn.no",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "Abels1",
				Interval:   timesutil.FromDuration(time.Second * 5),
				Priority:   1,
				CheckType:  "TCP-FULL",
			},
			dryRun: true,
			want:   timesutil.FromDuration(time.Second * 5),
		},
		{
			name: "baseinterval-5-priority-2",
			config: model.GSLBConfig{
				ServiceID:  "123",
				Fqdn:       "test.nhn.no",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "Abels1",
				Interval:   timesutil.FromDuration(time.Second * 5),
				Priority:   2,
				CheckType:  "TCP-FULL",
			},
			dryRun: true,
			want:   timesutil.FromDuration(time.Second * 5),
		},
		{
			name: "baseinterval-5-priority-3",
			config: model.GSLBConfig{
				ServiceID:  "123",
				Fqdn:       "test.nhn.no",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "Abels1",
				Interval:   timesutil.FromDuration(time.Second * 5),
				Priority:   3,
				CheckType:  "TCP-FULL",
			},
			dryRun: true,
			want:   timesutil.FromDuration(time.Second * 5),
		},
		{
			name: "baseinterval-5-priority-4",
			config: model.GSLBConfig{
				ServiceID:  "123",
				Fqdn:       "test.nhn.no",
				Address:    &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:       "80",
				Datacenter: "Abels1",
				Interval:   timesutil.FromDuration(time.Second * 5),
				Priority:   4,
				CheckType:  "TCP-FULL",
			},
			dryRun: true,
			want:   timesutil.FromDuration(time.Second * 5),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewServiceFromGSLBConfig(tt.config, WithDryRunChecks(tt.dryRun))
			if err != nil {
				t.Fatalf("could not construct receiver type: %v", err)
			}
			got := s.GetBaseInterval()

			if got != tt.want {
				t.Errorf("GetBaseInterval() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestService_ConfigChanged(t *testing.T) {
	localhostAddr := netip.MustParseAddr("127.0.0.1")
	localhostAddr2 := netip.MustParseAddr("127.0.0.1")
	baseConfig := model.GSLBConfig{
		ServiceID:        "svc-1",
		MemberOf:         "example.com",
		Fqdn:             "api.example.com",
		Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
		Port:             "443",
		Datacenter:       "dc1",
		Views:            []string{config.DNS().DefaultView()},
		Interval:         timesutil.FromDuration(10 * time.Second),
		Priority:         2,
		FailureThreshold: 3,
		CheckType:        "TCP-FULL",
	}
	tests := []struct {
		name   string // description of this test case
		config model.GSLBConfig
		// Named input parameters for target function.
		other model.GSLBConfig
		want  bool
	}{
		{
			name:   "unchanged-config",
			config: baseConfig,
			other: model.GSLBConfig{
				ServiceID:        "svc-1",
				MemberOf:         "example.com",
				Fqdn:             "api.example.com",
				Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr},
				Port:             "443",
				Datacenter:       "dc1",
				Views:            []string{config.DNS().DefaultView()},
				Interval:         timesutil.FromDuration(10 * time.Second),
				Priority:         2,
				FailureThreshold: 3,
				CheckType:        "TCP-FULL",
			},
			want: false,
		},
		{
			name:   "changed-fqdn",
			config: baseConfig,
			other: model.GSLBConfig{
				ServiceID:        "svc-1",
				MemberOf:         "example.com",
				Fqdn:             "api2.example.com",
				Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr2},
				Port:             "443",
				Datacenter:       "dc1",
				Views:            []string{config.DNS().DefaultView()},
				Interval:         timesutil.FromDuration(10 * time.Second),
				Priority:         2,
				FailureThreshold: 3,
				CheckType:        "TCP-FULL",
			},
			want: true,
		},
		{
			name:   "changed-priority",
			config: baseConfig,
			other: model.GSLBConfig{
				ServiceID:        "svc-1",
				MemberOf:         "example.com",
				Fqdn:             "api.example.com",
				Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr2},
				Port:             "443",
				Datacenter:       "dc1",
				Views:            []string{config.DNS().DefaultView()},
				Interval:         timesutil.FromDuration(10 * time.Second),
				Priority:         3,
				FailureThreshold: 3,
				CheckType:        "TCP-FULL",
			},
			want: true,
		},
		{
			name:   "changed-base-interval",
			config: baseConfig,
			other: model.GSLBConfig{
				ServiceID:        "svc-1",
				MemberOf:         "example.com",
				Fqdn:             "api.example.com",
				Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr2},
				Port:             "443",
				Datacenter:       "dc1",
				Views:            []string{config.DNS().DefaultView()},
				Interval:         timesutil.FromDuration(11 * time.Second),
				Priority:         2,
				FailureThreshold: 3,
				CheckType:        "TCP-FULL",
			},
			want: true,
		},
		{
			name:   "changed-port",
			config: baseConfig,
			other: model.GSLBConfig{
				ServiceID:        "svc-1",
				MemberOf:         "example.com",
				Fqdn:             "api.example.com",
				Address:          &ip.SingleStackAddr{Family: ip.SingleStack, IPv4: &localhostAddr2},
				Port:             "8080",
				Datacenter:       "dc1",
				Views:            []string{config.DNS().DefaultView()},
				Interval:         timesutil.FromDuration(10 * time.Second),
				Priority:         2,
				FailureThreshold: 3,
				CheckType:        "TCP-FULL",
			},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := NewServiceFromGSLBConfig(tt.config)
			if err != nil {
				t.Fatalf("could not construct receiver type: %v", err)
			}
			got := s.ConfigChanged(tt.other)

			if got != tt.want {
				t.Errorf("ConfigChanged() = %v, want %v", got, tt.want)
			}
		})
	}
}
