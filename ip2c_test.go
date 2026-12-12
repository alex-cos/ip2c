package ip2c_test

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alex-cos/ip2c"
	"github.com/stretchr/testify/assert"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestCheckIPv6NotSupported(t *testing.T) {
	t.Parallel()

	api := ip2c.NewWithClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			t.Errorf("unexpected request to %s", req.URL)
			return nil, http.ErrHandlerTimeout
		}),
	})

	for _, ip := range []string{"2001:4860:4860::8888", "fe80::1", "fd00::1", "::"} {
		resp, err := api.Check(ip)
		assert.ErrorIs(t, err, ip2c.ErrIPv6NotSupported, ip)
		assert.Nil(t, resp, ip)
	}

	_, err := api.Check("::ffff:127.0.0.1")
	assert.ErrorIs(t, err, ip2c.ErrLocalhost)
}

func TestCheckNonPublicIP(t *testing.T) {
	t.Parallel()

	api := ip2c.NewWithClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			t.Errorf("unexpected request to %s", req.URL)
			return nil, http.ErrHandlerTimeout
		}),
	})

	for _, ip := range []string{
		"10.0.0.1", "172.16.0.1", "192.168.1.1", // private
		"169.254.1.1",                  // link-local
		"224.0.0.1", "239.255.255.250", // multicast
		"0.0.0.0",         // unspecified
		"::ffff:10.0.0.1", // IPv4-mapped private
	} {
		resp, err := api.Check(ip)
		assert.ErrorIs(t, err, ip2c.ErrNonPublicIP, ip)
		assert.Nil(t, resp, ip)
	}
}

func TestCheckIPv4Mapped(t *testing.T) {
	t.Parallel()

	var path string
	api := ip2c.NewWithClient(&http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			path = req.URL.Path
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("1;US;USA;United States")),
			}, nil
		}),
	})

	resp, err := api.Check("::ffff:8.8.8.8")
	assert.Equal(t, "/8.8.8.8", path)
	if assert.NoError(t, err) {
		assert.Equal(t, "US", resp.CountryCode)
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()

	api := ip2c.NewWithTimeout(5 * time.Second)

	resp, err := api.Check("94.238.20.184")
	assert.NoError(t, err)
	if !testing.Short() {
		fmt.Printf("resp = %+v\n", resp)
	}
	assert.Equal(t, "FR", resp.CountryCode)
	assert.Equal(t, "France", resp.CountryName)

	resp, err = api.Check("111.229.215.194")
	assert.NoError(t, err)
	if !testing.Short() {
		fmt.Printf("resp = %+v\n", resp)
	}
	assert.Equal(t, "CN", resp.CountryCode)
	assert.Equal(t, "China", resp.CountryName)

	resp, err = api.Check("103.248.33.51")
	assert.NoError(t, err)
	if !testing.Short() {
		fmt.Printf("resp = %+v\n", resp)
	}
	assert.Equal(t, "IN", resp.CountryCode)
	assert.Equal(t, "India", resp.CountryName)
}

func TestCheckError(t *testing.T) {
	t.Parallel()

	api := ip2c.New()

	resp, err := api.Check("127.0.0.1")
	assert.Error(t, err)
	assert.Equal(t, (*ip2c.CheckResponseAPI)(nil), resp)
	assert.ErrorContains(t, err, "can't check localhost ipaddress")

	resp, err = api.Check("::1")
	assert.Error(t, err)
	assert.Equal(t, (*ip2c.CheckResponseAPI)(nil), resp)
	assert.ErrorContains(t, err, "can't check localhost ipaddress")

	resp, err = api.Check("abcd")
	assert.Error(t, err)
	assert.Equal(t, (*ip2c.CheckResponseAPI)(nil), resp)
	assert.ErrorContains(t, err, "invalid IP address")
}
