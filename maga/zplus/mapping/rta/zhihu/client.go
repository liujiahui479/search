package zhihu

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"time"

	zhrtapb "git.in.zhihu.com/one-rpc-go/protobuf-zh_rta/ad-engine/zh_rta"

	"github.com/duke-git/lancet/slice"
	"google.golang.org/protobuf/proto"
)

var (
	InvalidStatusCodeErr = errors.New("status code not 200")
	TimeoutStatusCodeErr = errors.New("status code means timeout")
)

var timeoutStatusCodes = []int{http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout}

const (
	defaultHTTPTimeout = 60 * time.Millisecond
	contentTypeProto   = "application/x-protobuf"
)

type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{httpClient: &http.Client{Timeout: defaultHTTPTimeout}}
}

func NewClientWithHTTP(c *http.Client) *Client {
	if c == nil {
		return NewClient()
	}
	return &Client{httpClient: c}
}

func (c *Client) PostProtobuf(ctx context.Context, bidURL string, req *zhrtapb.Request) (*zhrtapb.Response, int, error) {
	body, err := proto.Marshal(req)
	if err != nil {
		return nil, 0, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, bidURL, bytes.NewReader(body))
	if err != nil {
		return nil, 0, err
	}
	httpReq.Header.Set("Content-Type", contentTypeProto)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		if isTimeoutErr(err) {
			return nil, 0, TimeoutStatusCodeErr
		}
		return nil, 0, err
	}
	defer resp.Body.Close()

	incrementHTTPCode(resp.StatusCode)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}

	if resp.StatusCode != http.StatusOK && slice.Contain(timeoutStatusCodes, resp.StatusCode) {
		return nil, resp.StatusCode, TimeoutStatusCodeErr
	}
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, InvalidStatusCodeErr
	}
	if len(respBytes) == 0 {
		return nil, resp.StatusCode, errors.New("empty response body")
	}

	out := &zhrtapb.Response{}
	if err = proto.Unmarshal(respBytes, out); err != nil {
		return nil, resp.StatusCode, err
	}
	return out, resp.StatusCode, nil
}

func isTimeoutErr(err error) bool {
	if err == nil {
		return false
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return ue.Timeout()
	}
	return false
}
