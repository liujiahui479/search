package dmpprod

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"
)

type RPCClient struct {
	client  dmp_prod.DmpProdServiceClient
	timeout time.Duration
}

func NewRPCClient(client dmp_prod.DmpProdServiceClient, timeout time.Duration) *RPCClient {
	return &RPCClient{client: client, timeout: timeout}
}

func (c *RPCClient) GetDmpCrowdsWithTimeout(ctx context.Context, userID int64, timeout time.Duration) ([]string, error) {
	if timeout == 0 {
		timeout = c.timeout
	}
	newCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := c.client.CrowdList(newCtx, &dmp_prod.CrowdListRequest{
		MemberID: userID,
	})
	if err != nil {
		return nil, err
	}

	crowds := make([]string, 0, len(resp.GetData().GetList()))
	for _, v := range resp.GetData().GetList() {
		if v != nil {
			crowds = append(crowds, strconv.FormatInt(v.CrowdID, 10))
		}
	}

	return crowds, nil
}

func (c *RPCClient) GetCrowdQuery(ctx context.Context, userID int64, crowdIDs []string) (*dmp_prod.CrowdQueryResponse, error) {
	req := &dmp_prod.CrowdQueryRequest{
		Member:   int32(userID),
		CrowdIds: crowdIDs,
	}
	return c.client.CrowdQuery(ctx, req)
}
