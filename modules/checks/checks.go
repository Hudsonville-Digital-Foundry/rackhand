// Package checks is the Status checks module: it checks that each service on Home answers at its
// address, so a tile shows up, down, or unknown, and a service that goes down shows on every open
// page within a round.
package checks

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"syscall"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"

	"rackhand/actions"
	"rackhand/core"
	"rackhand/models"
	"rackhand/tools"
)

const ID = "checks"

type Module struct {
	core.Defaults
}

func New() *Module { return &Module{} }

func (*Module) Manifest() core.Manifest {
	return core.Manifest{
		ID: ID, Name: "Status checks", Icon: "activity",
		Description: "Checks each service on Home answers at its address, and shows it up or down.",
	}
}

func (*Module) Fields() []core.Field {
	return []core.Field{
		{Key: "interval", Label: "Check every (seconds)", Kind: "number", Placeholder: "60", Help: "How often each service is checked. At least 15."},
		{Key: "timeout", Label: "Give up after (seconds)", Kind: "number", Placeholder: "5"},
		{Key: "skip_tls_verify", Label: "Accept self-signed certificates", Kind: "boolean", Help: "For services that serve their own certificate, such as Proxmox or TrueNAS."},
	}
}

func (*Module) Test(_ context.Context, settings core.Settings) error {
	_, err := optionsOf(settings)

	return err
}

func (m *Module) Register(app *laravel.Registrar) error {
	app.Ticks(laravel.Tick{
		Name:   "status-checks",
		Every:  15 * time.Second,
		Jitter: 2 * time.Second,
		When:   func(host laravel.Host) bool { return host.IsServer() },
		Run:    RunDue,
	})

	return nil
}

func (*Module) Tools() []tools.Tool {
	return []tools.Tool{{
		Name: "checks_run", Title: "Check services now",
		Description: "Check every service on Home right away, rather than waiting for the next round, and return what each check found.",
		Schema:      tools.Object(map[string]any{}), Effect: tools.Write,
		Run: func(ctx context.Context, _ tools.Call) (any, error) {
			if err := RunAll(ctx); err != nil {
				return nil, err
			}
			return actions.Services(ctx)
		},
	}}
}

type options struct {
	interval      time.Duration
	timeout       time.Duration
	skipTLSVerify bool
}

func optionsOf(settings core.Settings) (options, error) {
	o := options{interval: time.Minute, timeout: 5 * time.Second, skipTLSVerify: settings.Bool("skip_tls_verify")}
	if v := settings["interval"]; v != "" {
		seconds, err := strconv.Atoi(v)
		if err != nil || seconds < 15 || seconds > 86400 {
			return o, &actions.Problem{Field: "interval", Message: "Check every 15 to 86400 seconds."}
		}
		o.interval = time.Duration(seconds) * time.Second
	}
	if v := settings["timeout"]; v != "" {
		seconds, err := strconv.Atoi(v)
		if err != nil || seconds < 1 || seconds > 60 {
			return o, &actions.Problem{Field: "timeout", Message: "Give up after 1 to 60 seconds."}
		}
		o.timeout = time.Duration(seconds) * time.Second
	}

	return o, nil
}

// RunDue checks the services whose last check is older than the interval, while the module is on.
func RunDue(ctx context.Context) error {
	if !core.Enabled(ctx, ID) {
		return nil
	}

	return run(ctx, false)
}

// RunAll checks every service now.
func RunAll(ctx context.Context) error {
	return run(ctx, true)
}

func run(ctx context.Context, all bool) error {
	settings, err := core.SettingsOf(ctx, ID)
	if err != nil {
		return err
	}
	o, err := optionsOf(settings)
	if err != nil {
		return err
	}
	services, err := actions.Services(ctx)
	if err != nil {
		return err
	}

	client := clientFor(o)
	now := date.Now(ctx)
	var wg sync.WaitGroup
	results := make(chan result, len(services))
	for _, service := range services {
		if !service.CheckEnabled || service.URL == nil {
			continue
		}
		if !all && service.CheckedAt != nil && now.Sub(*service.CheckedAt) < o.interval {
			continue
		}
		wg.Go(func() { results <- check(ctx, client, service) })
	}
	wg.Wait()
	close(results)

	for r := range results {
		if err := actions.RecordCheck(ctx, r.service, r.status, r.code, r.latency); err != nil {
			slog.WarnContext(ctx, "checks: couldn't save a result", "service", r.service.Name, "error", err)
		}
	}

	return nil
}

type result struct {
	service models.Service
	status  string
	code    *int
	latency *int
}

// check calls the service's address. Anything below a 500 counts as up: a login page or a 401
// still means the service is answering.
func check(ctx context.Context, client *http.Client, service models.Service) result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, *service.URL, nil)
	if err != nil {
		return result{service: service, status: "down"}
	}
	req.Header.Set("User-Agent", "Rackhand status check")
	res, err := client.Do(req)
	if err != nil {
		return result{service: service, status: "down"}
	}
	res.Body.Close()

	latency := int(time.Since(start).Milliseconds())
	code := res.StatusCode
	status := "up"
	if code >= 500 {
		status = "down"
	}

	return result{service: service, status: status, code: &code, latency: &latency}
}

func clientFor(o options) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{Timeout: o.timeout, Control: refuseMetadata}).DialContext
	if o.skipTLSVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // the owner turned this on for self-signed lab services
	}

	return &http.Client{
		Timeout:   o.timeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// refuseMetadata keeps checks off link-local addresses, where cloud metadata services answer.
// Private lab addresses are what checks are for, so those are fine.
func refuseMetadata(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := addrPort.Addr().Unmap()
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return fmt.Errorf("checks: %s isn't a service address", ip)
	}

	return nil
}
