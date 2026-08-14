package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"git.in.zhihu.com/ad-engine/tower/script/feed/convert"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"google.golang.org/protobuf/encoding/protojson"
)

func main() {
	ctx := context.Background()

	converter := convert.NewThriftToGrpcConverter()
	jsonData, err := os.ReadFile("script/cli/request/search_req1.json")
	if err != nil {
		fmt.Println("read file error", err)
		return
	}
	request, err := converter.Convert(string(jsonData))
	if err != nil {
		fmt.Println("convert error", err)
		return
	}

	conn, err := basegrpc.DialContext(ctx, fmt.Sprintf("127.0.0.1:%s", "7070"))
	if err != nil {
		fmt.Println("dial error", err)
		return
	}
	client := promotion_deliver.NewPromotionDeliverServiceClient(conn)

	requestPb := &promotion_deliver.GetPromotionContentRequest{}
	err = protojson.Unmarshal([]byte(request), requestPb)
	if err != nil {
		fmt.Println("unmarshal error", err)
		return
	}
	response, err := client.GetPromotionContent(ctx, requestPb)
	if err != nil {

		return
	}

	jsonResponse, err := json.Marshal(response)
	if err != nil {
		fmt.Println("get promotion content error", err)
		return
	}

	fmt.Println(string(jsonResponse))

	return
}
