package caseclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/script/feed/convert"
	"math/rand"
	"time"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"

	"git.in.zhihu.com/go/base/tzone"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift"
	"git.in.zhihu.com/thrift-go/assigner_thrift"
	"google.golang.org/protobuf/encoding/protojson"
)

var clients = map[string]CaseClient{
	"adx":             &adxClient{},
	"plutus-adserver": &plutusClient{},
	"zplus-feed":      &ZplusFeedClient{},
	"zplus-search":    &ZplusSearchClient{},
}

func GetCaseClient(caseName string) (CaseClient, error) {
	client, ok := clients[caseName]
	if !ok {
		return nil, errors.New("case client not found")
	}
	return client, nil
}

type adxClient struct {
}

func (s *adxClient) RunTestCase(ctx context.Context, servicePort, caseID, request string) (string, error) {

	tZoneClient := tzone.NewClient("AssignerService",
		tzone.Timeout(time.Second),
		tzone.HostPort("127.0.0.1", servicePort))

	if tZoneClient == nil {
		return "", errors.New("tZoneClient is nil")
	}

	client := assigner_thrift.NewAssignerServiceClient(tZoneClient)

	thriftRequest := &assigner_thrift.Request{}
	err := json.Unmarshal([]byte(request), thriftRequest)
	if err != nil {
		return "", err
	}
	thriftRequest.SessionID = &caseID

	resp, err := client.GetAds(ctx, thriftRequest)
	if err != nil {
		return "", err
	}

	jsonResp, err := json.Marshal(resp)
	if err != nil {
		return "", err
	}

	return string(jsonResp), nil
}

type plutusClient struct {
}

func (s *plutusClient) RunTestCase(ctx context.Context, servicePort, pvID string, request string) (string, error) {

	thriftRequest := &assigner_engine_thrift.Request{}
	err := json.Unmarshal([]byte(request), thriftRequest)
	if err != nil {
		return "", err
	}

	memberIDs := []string{}
	clientIDs := []string{}

	if len(memberIDs) > 0 {
		thriftRequest.UserID = &memberIDs[rand.Intn(len(memberIDs))]
	}
	if len(clientIDs) > 0 {
		thriftRequest.Info["UDID"] = clientIDs[rand.Intn(len(clientIDs))]
	}

	thriftRequest.PvID = &pvID

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tZoneClient := tzone.NewClient("AssignerPlutusService",
		tzone.Timeout(4*time.Second),
		tzone.HostPort("127.0.0.1", servicePort))

	if tZoneClient == nil {
		return "", errors.New("tZone Client is nil")
	}

	client := assigner_engine_thrift.NewAssignerAdengineServiceClient(tZoneClient)

	resp, err := client.GetAds(ctx, thriftRequest)
	if err != nil {
		return "", err
	}

	return s.structureToJSONString(resp), nil
}

func (s *plutusClient) structureToJSONString(structure interface{}) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(structure); err != nil {
		return err.Error()
	}
	return buffer.String()
}

type ZplusFeedClient struct {
}

func (receiver *ZplusFeedClient) RunTestCase(ctx context.Context, servicePort, pvID string, request string) (string, error) {

	converter := convert.NewThriftToGrpcConverter()
	request, err := converter.Convert(request)
	if err != nil {
		return "", err
	}

	conn, err := basegrpc.DialContext(ctx, fmt.Sprintf("127.0.0.1:%s", servicePort))
	if err != nil {
		return "", err
	}
	client := promotion_deliver.NewPromotionDeliverServiceClient(conn)

	requestPb := &promotion_deliver.GetPromotionContentRequest{}
	err = json.Unmarshal([]byte(request), requestPb)
	if err != nil {
		return "", err
	}
	requestPb.RequestId = &pvID
	response, err := client.GetPromotionContent(ctx, requestPb)
	if err != nil {
		return "", err
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		return "", err
	}

	return string(jsonResponse), nil
}

type ZplusSearchClient struct {
}

func (receiver *ZplusSearchClient) RunTestCase(ctx context.Context, servicePort, pvID string, request string) (string, error) {

	converter := convert.NewThriftToGrpcConverter()
	request, err := converter.Convert(request)
	if err != nil {
		return "", err
	}

	conn, err := basegrpc.DialContext(ctx, fmt.Sprintf("127.0.0.1:%s", servicePort))
	if err != nil {
		return "", err
	}
	client := promotion_deliver.NewPromotionDeliverServiceClient(conn)

	requestPb := &promotion_deliver.GetPromotionContentRequest{}
	err = protojson.Unmarshal([]byte(request), requestPb)
	if err != nil {
		return "", err
	}
	requestPb.RequestId = &pvID
	response, err := client.GetPromotionContent(ctx, requestPb)
	if err != nil {
		return "", err
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		return "", err
	}

	return string(jsonResponse), nil
}
