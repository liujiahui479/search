package tagcore

import (
	"context"
	"errors"
	"strconv"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"

	"git.in.zhihu.com/ad-engine/tower/maga/util/tagconv"
)

type RPCClient struct {
	client  tag_core.TagServiceClient
	timeout time.Duration

	citySDK      *tagconv.CitySDK
	appGroupCode string
	sceneCode    string
}

func NewRPCClient(client tag_core.TagServiceClient, timeout time.Duration, appGroupCode, sceneCode string) (*RPCClient, error) {
	citySDk := tagconv.NewCitySDK()
	if citySDk == nil {
		return nil, errors.New("city sdk init fail")
	}

	return &RPCClient{
		client:       client,
		timeout:      timeout,
		citySDK:      citySDk,
		appGroupCode: appGroupCode,
		sceneCode:    sceneCode,
	}, nil
}

func (c *RPCClient) GetTagWithTimeout(ctx context.Context, userID int64, timeout time.Duration) (*tagconv.TagUserProfile, error) {
	if timeout == 0 {
		timeout = c.timeout
	}
	ctx2, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	resp, err := c.client.BatchGetTag(ctx2, &tag_core.BatchGetTagRequest{
		ObjParams: []*tag_core.ObjParams{
			{
				ObjID:   strconv.FormatInt(userID, 10),
				ObjType: tag_core.ObjType_User,
			},
		},
		AppGroupCode: c.appGroupCode,
		SceneCode:    c.sceneCode,
	})
	if err != nil {
		return nil, err
	}

	if resp == nil || len(resp.Profile) == 0 {
		return nil, ErrProfileNotFound
	}
	return tagconv.GetTagUserProfile(userID, resp, c.citySDK), nil
}
