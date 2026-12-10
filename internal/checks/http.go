package checks

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/vitistack/gslb-operator/internal/config"
	model "github.com/vitistack/gslb-operator/pkg/models/service"
)

type HTTPChecker struct {
	*RoundTripper
	url       string
	client    *http.Client
	validator *LuaValidator
}

func NewHTTPChecker(url, dialAddr string, timeout time.Duration, validationScripts ...*model.LuaScript) Checker {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.IdleConnTimeout = timeout * 2
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}

	if dialAddr != "" {
		dialer := &net.Dialer{Timeout: timeout}

		transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, dialAddr)
		}
	}

	var validator *LuaValidator
	for _, script := range validationScripts {
		if script != nil && string(*script) != "" {
			validator = &LuaValidator{script: string(*script)}
		}
	}

	return &HTTPChecker{
		RoundTripper: NewRoundtripper(),
		url:          url,
		client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
		validator: validator,
	}
}

func (c *HTTPChecker) Check() *HealthCheckResult {
	c.startRecording()
	req, err := http.NewRequest(http.MethodGet, c.url, nil)
	if err != nil {
		c.endRecording()
		return &HealthCheckResult{
			err:       err,
			Success:   false,
			CheckTime: c.lastCheck(),
		}
	}

	req.Header.Set("User-Agent", "GSLB/"+config.Version)
	resp, err := c.client.Do(req)
	c.endRecording()

	defer func() {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
	}()

	if err != nil {
		return &HealthCheckResult{
			err:       err,
			Success:   false,
			CheckTime: c.lastCheck(),
		}
	}

	if c.validator != nil { // run custom validation instead
		validateErr := c.validator.Validate(resp)
		return &HealthCheckResult{
			err:       validateErr,
			Success:   validateErr == nil,
			CheckTime: c.lastCheck(),
		}
	}
	statusOk := resp.StatusCode >= 200 && resp.StatusCode < 300 // 2XX responsecode
	if !statusOk {
		return &HealthCheckResult{
			err:       fmt.Errorf("service un-available: %d", resp.StatusCode),
			Success:   false,
			CheckTime: c.lastCheck(),
		}
	}
	return &HealthCheckResult{
		err:       nil,
		Success:   true,
		CheckTime: c.lastCheck(),
	}
}

func (c *HTTPChecker) Roundtrip() time.Duration {
	return c.AverageRoundtripTime()
}

func (c *HTTPChecker) Close() {
	c.client.CloseIdleConnections()
}
