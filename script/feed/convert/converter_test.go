package convert

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"testing"

	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestThriftToGrpcConverter_Convert(t *testing.T) {
	bytes, i2 := ioutil.ReadFile("search_pb.json")
	if i2 != nil {
		fmt.Println(i2)
	}
	var str string = string(bytes)

	fmt.Println("before ", len(str))

	converter := NewThriftToGrpcConverter()
	convert, err := converter.Convert(str)
	if err != nil {
		fmt.Println("Conversion error:", err)
	}

	var result map[string]interface{}
	err = json.Unmarshal([]byte(convert), &result)
	if err != nil {
		fmt.Println("JSON unmarshal error:", err)
	} else {
		fmt.Println("Converted values:")
		fmt.Println("Zone:", result["zone"])
		fmt.Println("Platform:", result["platform"])
		fmt.Println("Source:", result["source"])
		fmt.Println("Member ID:", result["member_id"])
	}

	requestPb := &promotion_deliver.GetPromotionContentRequest{}
	err = protojson.Unmarshal([]byte(convert), requestPb)
	if err != nil {
		fmt.Println("Protobuf unmarshal error:", err)
	}

	finalBytes, err := json.Marshal(requestPb)
	if err != nil {
		return
	}

	fmt.Println("after convert length:", len(finalBytes))
	fmt.Println("Final values:", requestPb.Zone, requestPb.Platform, requestPb.MemberId, requestPb.Source, requestPb.QueryProfile)
}
