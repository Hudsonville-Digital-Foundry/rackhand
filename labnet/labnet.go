// Package labnet is the HTTP client modules use to reach the lab's own systems, such as Proxmox or
// Alertmanager. Private addresses are what it's for, so it allows them; it only stays off
// link-local addresses, where cloud metadata services answer.
package labnet

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"syscall"
	"time"
)

// Client returns an HTTP client for lab services. Insecure accepts self-signed certificates, which
// Proxmox and TrueNAS serve out of the box. It never follows redirects.
func Client(timeout time.Duration, insecure bool) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{Timeout: timeout, Control: refuseMetadata}).DialContext
	if insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // the owner turned this on for self-signed lab services
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func refuseMetadata(_, address string, _ syscall.RawConn) error {
	addrPort, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := addrPort.Addr().Unmap()
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast() {
		return fmt.Errorf("%s isn't a lab service address", ip)
	}

	return nil
}
