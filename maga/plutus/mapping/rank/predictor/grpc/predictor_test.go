package grpc

import (
	"testing"

	"git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
)

type fakePredictorServer struct {
	predictor.UnimplementedPredictorServer
}

func TestNewPredictorGrpcInProcess(t *testing.T) {
	server := &fakePredictorServer{}
	predictorGrpc := NewPredictorGrpcInProcess(server, nil)

	if predictorGrpc.inProcessServer != server {
		t.Fatal("NewPredictorGrpcInProcess() did not retain the in-process server")
	}
}
