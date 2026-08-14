package testclient

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sync"
	"time"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	api "git.in.zhihu.com/one-rpc-go/grpc-task-test-service/testservice/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

type TestClient struct {
	clients sync.Map
}

type Client interface {
	GetClient(taskID string) (Client, error)
}

func NewTestClient() *TestClient {
	return &TestClient{
		clients: sync.Map{},
	}
}

func (c *TestClient) GetClient(targetName string, cloudName string, sandBox string) (api.TaskControllerClient, error) {
	if targetName == "" {
		return nil, fmt.Errorf("cloud app :%v targetName is empty", cloudName)
	}
	if sandBox != "" {
		re := regexp.MustCompile(`.*--(.*)$`)
		boxID := re.FindStringSubmatch(sandBox)
		if len(boxID) <= 1 {
			return nil, fmt.Errorf("invalid sandbox : %s", sandBox)
		}
		targetName = fmt.Sprintf("%s--%s", targetName, boxID[1])
	}
	if os.Getenv("LOCAL") == "true" {
		targetName = "127.0.0.1:9999"
	}

	fmt.Println("targetName:", targetName)
	client, ok := c.clients.Load(targetName)
	if !ok {
		var err error
		client, err = c.NewClient(targetName)
		if err != nil {
			return nil, err
		}
		c.clients.Store(targetName, client)
	}

	return client.(api.TaskControllerClient), nil
}

func (c *TestClient) NewClient(targetName string) (api.TaskControllerClient, error) {

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	var conn *grpc.ClientConn
	var err error

	conn, err = basegrpc.DialContext(ctx, targetName, grpc.WithKeepaliveParams(keepalive.ClientParameters{
		Time:                30 * time.Second,
		Timeout:             5 * time.Second,
		PermitWithoutStream: true,
	}),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(30*1024*1024),
			grpc.MaxCallSendMsgSize(30*1024*1024),
		),
	)
	if err != nil {
		return nil, err
	}

	testClient := api.NewTaskControllerClient(conn)
	return testClient, nil
}

const connNum = 20

func UnaryClientInterceptor(timeout time.Duration) grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		timedCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		return invoker(timedCtx, method, req, reply, cc, opts...)
	}
}
