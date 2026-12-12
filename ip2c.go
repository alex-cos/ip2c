package ip2c

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/alex-cos/restc"
)

const (
	// APIURL is the official ip2c API Endpoint.
	APIURL = "https://ip2c.org"
)

// ----------------------------------------------------------------------------
// Structures
// ----------------------------------------------------------------------------

// IP2CAPI represents an ip2c IP2CAPI Client connection.
type IP2CAPI struct {
	client *restc.Client
}

func New() IP2C {
	return NewWithClient(http.DefaultClient)
}

func NewWithClient(httpClient *http.Client) IP2C {
	return NewWithClientTimeout(httpClient, restc.DefaultTimeout)
}

func NewWithTimeout(timeout time.Duration) IP2C {
	return NewWithClientTimeout(http.DefaultClient, timeout)
}

func NewWithClientTimeout(
	httpClient *http.Client,
	timeout time.Duration,
) IP2C {
	client := restc.NewWithClientTimeout(APIURL, httpClient, timeout)
	client.SetRedirectPolicy(restc.NoRedirect)
	client.SetRetryCount(1)
	client.SetRetryWaitTime(200 * time.Millisecond)
	client.SetRetryMaxWaitTime(time.Second)

	return &IP2CAPI{
		client: client,
	}
}

func (api *IP2CAPI) Check(ipAddress string) (*CheckResponseAPI, error) {
	return api.CheckWithContext(context.Background(), ipAddress)
}

// CheckWithContext looks up the country of an IPv4 address.
// IPv4-mapped IPv6 addresses (::ffff:a.b.c.d) are looked up as IPv4.
// Any other IPv6 address returns ErrIPv6NotSupported, as ip2c.org only handles IPv4.
// Loopback addresses return ErrLocalhost. Private, link-local, multicast and
// unspecified addresses return ErrNonPublicIP. None of these are sent to ip2c.org.
func (api *IP2CAPI) CheckWithContext(ctx context.Context, ipAddress string) (*CheckResponseAPI, error) {
	parsed := net.ParseIP(ipAddress)
	if parsed == nil {
		return nil, ErrInvalidIP
	}

	if parsed.IsLoopback() {
		return nil, ErrLocalhost
	}

	ipv4 := parsed.To4()
	if ipv4 == nil {
		return nil, ErrIPv6NotSupported
	}

	if ipv4.IsPrivate() || ipv4.IsLinkLocalUnicast() || ipv4.IsMulticast() || ipv4.IsUnspecified() {
		return nil, ErrNonPublicIP
	}

	req := restc.Get(ipv4.String())
	resp, err := api.client.ExecuteWithContext(ctx, req)
	if err != nil {
		return nil, ErrDoRequest(err)
	}

	fields := strings.SplitN(strings.TrimSpace(string(resp.Bytes())), ";", 4)
	if len(fields) < 4 {
		return nil, ErrBadFormat
	}
	switch fields[0] {
	case "0":
		return nil, ErrUnexpected
	case "1":
		return &CheckResponseAPI{
			CountryCode: strings.ToUpper(fields[1]),
			CountryName: fields[3],
		}, nil
	case "2":
		return nil, ErrNotFound
	default:
		return nil, ErrUnexpected
	}
}
