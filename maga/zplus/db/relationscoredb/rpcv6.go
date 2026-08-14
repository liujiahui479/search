package relationscoredb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	tritonrpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/tritoninference"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/genericdb/paginator"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	triton "git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"
)

const (
	statsdTimingRPCV6 = "zplus-engine.timing.triton_rel.rpc"
	statsdRPCV6Call   = "zplus-engine.triton_rel.rpc.call.%s.count"

	tritonRelQueryInputName  = "query"
	tritonRelTextsInputName  = "texts"
	tritonRelScoreOutputName = "scores"
)

type RPCKVV6 struct {
	Client    *tritonrpc.RPCClient `inject:"tritonRelRPCClient"`
	ModelName string               `inject:"tritonRelModelName"`
	PageSize  int                  `inject:"pageSize"`
}

func (r *RPCKVV6) InitKV(_ map[string]string) (any, error) {
	return paginator.New[Key, *item.Relation](r, r.PageSize), nil
}

func NewRPCKVV6(client *tritonrpc.RPCClient, modelName string) *RPCKVV6 {
	return &RPCKVV6{
		Client:    client,
		ModelName: modelName,
	}
}

func (r *RPCKVV6) Get(ctx context.Context, keys []Key) (map[Key]*item.Relation, error) {
	timeNow := time.Now()
	defer func() {
		statsd.Timing(statsdTimingRPCV6, time.Since(timeNow))
	}()

	if len(keys) == 0 {
		return map[Key]*item.Relation{}, nil
	}

	statsd.Increment(fmt.Sprintf(statsdRPCV6Call, "request"))

	reqCtx, ok := FromContext(ctx)
	if !ok {
		return nil, errors.New("invalid relationscoredb context")
	}

	query := reqCtx.Query

	req := r.buildRequest(query, keys)
	resp, err := r.Client.ModelInfer(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("triton model infer: %w", err)
	}
	if resp == nil {
		return nil, errors.New("triton model infer response is nil")
	}

	scores, err := r.parseScores(resp, len(keys))
	if err != nil {
		return nil, fmt.Errorf("parse triton scores: %w", err)
	}

	statsd.Increment(fmt.Sprintf(statsdRPCV6Call, "success"))

	result := make(map[Key]*item.Relation, len(keys))
	for idx, key := range keys {
		result[key] = &item.Relation{
			RelationScore: float64(scores[idx]),
			RelPredicted:  true,
		}
	}
	return result, nil
}

func (r *RPCKVV6) buildRequest(query string, keys []Key) *triton.ModelInferRequest {

	textsContents := &triton.InferTensorContents{
		BytesContents: make([][]byte, 0, len(keys)*2),
	}
	for _, key := range keys {
		textsContents.BytesContents = append(textsContents.BytesContents, []byte(key.Title))
		textsContents.BytesContents = append(textsContents.BytesContents, []byte(key.Snippet))
	}

	return &triton.ModelInferRequest{
		ModelName: r.ModelName,
		Inputs: []*triton.ModelInferRequest_InferInputTensor{
			{
				Name:     tritonRelQueryInputName,
				Datatype: "BYTES",
				Shape:    []int64{1},
				Contents: &triton.InferTensorContents{
					BytesContents: [][]byte{[]byte(query)},
				},
			},
			{
				Name:     tritonRelTextsInputName,
				Datatype: "BYTES",
				Shape:    []int64{int64(len(keys)), 2},
				Contents: textsContents,
			},
		},
		Outputs: []*triton.ModelInferRequest_InferRequestedOutputTensor{
			{Name: tritonRelScoreOutputName},
		},
	}
}

func (r *RPCKVV6) parseScores(resp *triton.ModelInferResponse, expectedCount int) ([]float32, error) {
	if len(resp.Outputs) == 0 || len(resp.RawOutputContents) == 0 {
		return nil, errors.New("triton response has no outputs")
	}
	if resp.Outputs[0].GetName() != tritonRelScoreOutputName {
		return nil, fmt.Errorf("unexpected output name: %s", resp.Outputs[0].GetName())
	}
	scores, err := r.bytesToFloat32(resp.RawOutputContents[0])
	if err != nil {
		return nil, err
	}
	if len(scores) != expectedCount {
		return nil, fmt.Errorf("scores count mismatch: want=%d, got=%d", expectedCount, len(scores))
	}
	return scores, nil
}

func (r *RPCKVV6) Set(_ context.Context, _ map[Key]*item.Relation) error {
	return nil
}

func (r *RPCKVV6) Del(_ context.Context, _ []Key) error {
	return nil
}

func (r *RPCKVV6) bytesToFloat32(raw []byte) ([]float32, error) {
	const bytePerFloat = 4
	count := len(raw) / bytePerFloat
	out := make([]float32, count)
	for i := 0; i < count; i++ {
		chunk := raw[i*bytePerFloat : i*bytePerFloat+bytePerFloat]
		var v float32
		if err := binary.Read(bytes.NewReader(chunk), binary.LittleEndian, &v); err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}
