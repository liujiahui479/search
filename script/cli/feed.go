package main

import (
	"context"
	"encoding/json"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/testservice/caseclient"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run cmd/cli/feed.go request-xxx.json")
		return
	}

	zplusClient := caseclient.ZplusFeedClient{}

	bytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	response, err := zplusClient.RunTestCase(context.Background(), "1926", "1", string(bytes))
	if err != nil {
		fmt.Println(err)
		return
	}
	responseBytes, err := json.Marshal(response)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(string(responseBytes))
}
