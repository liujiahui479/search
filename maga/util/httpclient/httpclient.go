package httpclient

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/box/circuitbreaker/failsafe"
)

var ErrHTTPRespNil = errors.New("err http resp nil")

type Client struct {
	client  *http.Client
	timeout time.Duration
}

func NewClient(httpClient *http.Client, timeout time.Duration) *Client {
	return &Client{client: httpClient, timeout: timeout}
}

func (c *Client) PostSafe(ctx2 context.Context, url string, body io.Reader, header map[string]string) ([]byte, error) {
	var res []byte
	var err error

	host := c.urlHost(url)
	name := "http.post"
	if host != "" {
		name += "." + host
	}
	runFunc := func(ctx context.Context) error {
		res, err = c.Post(ctx, url, body, header)
		return err
	}

	fallbackFunc := func(ctx context.Context, err error) error {
		if err != nil {
			log.Error(ctx, name, " ", err)
		}
		return nil
	}

	_ = failsafe.Execute(ctx2, name, runFunc, fallbackFunc)

	return res, err
}

func (c *Client) Post(ctx context.Context, url string, body io.Reader, header map[string]string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, url, body)
	if reqErr != nil {
		return nil, reqErr
	}

	for k, v := range header {
		req.Header.Set(k, v)
	}

	res, e := c.client.Do(req)
	if e != nil {
		return nil, e
	}

	if res == nil {
		return nil, ErrHTTPRespNil
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", res.StatusCode)
	}

	resBytes, resErr := io.ReadAll(res.Body)
	if resErr != nil {
		return nil, resErr
	}

	return resBytes, nil
}

func (c *Client) urlHost(url string) string {
	fields := strings.Split(url, "/")
	var host string
	for _, field := range fields {
		if field == "" {
			continue
		}
		if strings.HasPrefix(field, "http") {
			continue
		}
		host = field
		break
	}
	return strings.ReplaceAll(host, ".", "_")
}

func (c *Client) Get(ctx context.Context, url string, header map[string]string) ([]byte, error) {
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if reqErr != nil {
		return nil, fmt.Errorf("http get request %s url %s", reqErr.Error(), url)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, e := c.client.Do(req)
	if e != nil {
		return nil, e
	}
	if res == nil {
		return nil, fmt.Errorf("http get[%s] res is nil", url)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil, fmt.Errorf("status code: %d", res.StatusCode)
	}
	resBytes, resErr := io.ReadAll(res.Body)
	if resErr != nil {
		return nil, fmt.Errorf("http get[%s] read body[%s]", url, resErr.Error())
	}
	return resBytes, nil
}
