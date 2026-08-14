package http

import (
	"crypto/tls"
	"net"
	"net/http"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

type HTTPClient struct{}

func (h *HTTPClient) GenerateResource(name string, config map[string]string) (any, error) {
	httpClient := newHTTPClient()

	var duration time.Duration
	var err error
	if to, ok := config["timeout"]; ok {
		duration, err = time.ParseDuration(to)
		if err != nil {
			return nil, err
		}
	}
	return httpclient.NewClient(httpClient, duration), nil
}

func newHTTPClient() *http.Client {
	transport := newTransport()
	httpClient := &http.Client{Transport: transport}
	return httpClient
}

func newTransport() *http.Transport {
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}
	transport.MaxIdleConnsPerHost = 128
	transport.MaxIdleConns = 1024
	transport.IdleConnTimeout = time.Minute
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	return transport
}
