package dmpdb

import (
	"context"
	"strconv"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-dmp_prod/dmp_prod"
)

type DmpRpcBox struct {
	Client  dmp_prod.DmpProdServiceClient `inject:"dmpService"`
	Timeout time.Duration                 `inject:"timeout"`
}

func (c *DmpRpcBox) InitKV(config map[string]string) (any, error) {
	return c, nil
}

func NewRPCClient(client dmp_prod.DmpProdServiceClient, timeout time.Duration) *DmpRpcBox {
	return &DmpRpcBox{Client: client, Timeout: timeout}
}

func (c *DmpRpcBox) GetDmpCrowdsWithTimeout(ctx context.Context, userID int64, timeout time.Duration) ([]string, error) {
	if timeout == 0 {
		timeout = c.Timeout
	}
	newCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := c.Client.CrowdList(newCtx, &dmp_prod.CrowdListRequest{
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

func (c *DmpRpcBox) GetCrowdQuery(ctx context.Context, userID int64, crowdIDs []string) (*dmp_prod.CrowdQueryResponse, error) {
	req := &dmp_prod.CrowdQueryRequest{
		Member:   int32(userID),
		CrowdIds: crowdIDs,
	}
	return c.Client.CrowdQuery(ctx, req)
}
