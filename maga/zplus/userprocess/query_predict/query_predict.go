package query_predict

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	"git.in.zhihu.com/go/base/telemetry/log"
	trition_client "git.in.zhihu.com/one-rpc-go/grpc-aisp_triton_inference/inference"
	"github.com/samber/lo"
)

const (
	maxBatchSize       = 1
	textMaxLength      = 512
	byteCountOfFloat32 = 4
)

type QueryEmbeddingLogic struct {
	*model.FrameUserLogic
	Client           trition_client.GRPCInferenceServiceClient `inject:"queryEmbeddingPredictService"`
	ModelName        string                                    `inject:"modelName"`
	ModelInput       string                                    `inject:"modelInput"`
	ModelOutput      string                                    `inject:"modelOutput"`
	Timeout          int64                                     `inject:"timeout"`
	ModelNameVersion string                                    `inject:"ModelNameVersion"`
}

func NewQueryEmbeddingLogic(name string,
	config map[string]string,
	client trition_client.GRPCInferenceServiceClient,
	modelName string,
	modelInput string,
	modelOutput string,
	ModelNameVersion string,
) *QueryEmbeddingLogic {
	timeout, err := strconv.ParseInt(config["timeout"], 10, 64)
	if err != nil {
		timeout = 85
	}
	logic := &QueryEmbeddingLogic{
		FrameUserLogic:   model.NewFrameUserLogic(name, config),
		Client:           client,
		ModelName:        modelName,
		ModelInput:       modelInput,
		ModelOutput:      modelOutput,
		Timeout:          timeout,
		ModelNameVersion: ModelNameVersion,
	}
	logic.UserFunc = logic.userFunc
	return logic
}

func (l *QueryEmbeddingLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.FrameUserLogic = model.NewFrameUserLogic(name, config)
	l.UserFunc = l.userFunc
	return l, nil
}

func (l *QueryEmbeddingLogic) userFunc(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)
	queryInfo := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).Features.QueryInfo
	query := queryInfo.Query

	bizContext.Features.QueryInfo.PrerankModelNameVersion = l.ModelNameVersion

	embeddingRes := l.BatchInferEmbedding(ctx, []string{query})

	if len(embeddingRes) != 1 {
		log.Errorf(ctx, "embeddingRes length not equal to tags length")
		return fmt.Errorf("embeddingRes length not equal to tags length")
	}

	if bizContext.Features == nil {
		bizContext.Features = &zplusContext.FeatureSet{}
	}

	if bizContext.Features.QueryInfo == nil {
		bizContext.Features.QueryInfo = &zplusContext.QueryInfo{}
	}
	bizContext.Features.QueryInfo.PrerankQueryEmbedding = embeddingRes[0]

	return nil
}

func (l *QueryEmbeddingLogic) BatchInferEmbedding(ctx context.Context, texts []string) [][]float32 {
	return l.BatchInferEmbeddingBySize(ctx, texts)
}

func (l *QueryEmbeddingLogic) BatchInferEmbeddingBySize(ctx context.Context, texts []string) [][]float32 {
	formatTexts := lo.Map(texts, func(text string, _ int) string {
		str := []rune(text)
		return string(str[:min(textMaxLength, len(str))])
	})

	var inferResult [][]float32
	if len(texts) == 0 {
		return inferResult
	}

	textStrs := texts

	inferContents := &trition_client.InferTensorContents{
		BytesContents: lo.Map(textStrs, func(text string, _ int) []byte {
			return []byte(text)
		}),
	}

	batchSize := int64(len(textStrs))

	inferInputs := []*trition_client.ModelInferRequest_InferInputTensor{
		{
			Name:     l.ModelInput,
			Datatype: "BYTES",
			Shape:    []int64{batchSize, 1},
			Contents: inferContents,
		},
	}

	inferOutputs := []*trition_client.ModelInferRequest_InferRequestedOutputTensor{
		{
			Name: l.ModelOutput,
		},
	}

	modelInferRequest := &trition_client.ModelInferRequest{
		ModelName: l.ModelName,
		Inputs:    inferInputs,
		Outputs:   inferOutputs,
	}

	newCtx, cancel := context.WithTimeout(ctx, time.Millisecond*time.Duration(l.Timeout))
	defer cancel()

	response, err := l.Client.ModelInfer(newCtx, modelInferRequest)
	if err != nil {
		log.Errorf(ctx, "model infer error. modelName=%s. error=%v", l.ModelName, err)
		return nil
	}

	output, index, ok := lo.FindIndexOf(response.Outputs, func(item *trition_client.ModelInferResponse_InferOutputTensor) bool {
		return item.Name == l.ModelOutput
	})
	if !ok {
		log.Errorf(ctx, "model infer response error. modelName=%s", l.ModelName)
		return nil
	}

	rawOutputContent := response.RawOutputContents[index]

	resMap := parseResponseMap(ctx, textStrs, output, rawOutputContent)

	for _, text := range formatTexts {
		inferResult = append(inferResult, resMap[text])
	}
	return inferResult
}

func parseResponseMap(ctx context.Context, textStrs []string, output *trition_client.ModelInferResponse_InferOutputTensor,
	rawOutputContent []byte,
) map[string][]float32 {
	firstShape := int(output.GetShape()[0])
	secondShape := int(output.GetShape()[1])

	dataType := output.Datatype
	result := map[string][]float32{}
	switch dataType {
	case "FP32":
		float32Value, err := ConvertByteArrayToFloat32Array(rawOutputContent)
		if err != nil {
			log.Errorf(ctx, "ConvertByteArrayToFloat32Array error")
		}

		multiDimValue := Split1DArrayToMultiDArray(float32Value, firstShape, secondShape)
		if len(multiDimValue) != len(textStrs) {
			log.Errorf(ctx, "Split1DArrayToMultiDArray not equal")
		}

		for i, text := range textStrs {
			result[text] = multiDimValue[i]
		}
	default:
		log.Errorf(ctx, "error datatype. got dataType=%s", dataType)
	}

	return result
}

func ConvertByteArrayToFloat32Array(originBytes []byte) ([]float32, error) {
	floatCount := len(originBytes) / byteCountOfFloat32
	retvals := make([]float32, floatCount)
	for i := 0; i < floatCount; i++ {
		floatBytes := originBytes[i*byteCountOfFloat32 : i*byteCountOfFloat32+byteCountOfFloat32]
		buf := bytes.NewBuffer(floatBytes)
		var retval float32
		err := binary.Read(buf, binary.LittleEndian, &retval)
		if err != nil {
			ctx := context.Background()
			log.WithError(ctx, err).Error(ctx, "parse []byte to []float32 error")
			return nil, err
		}
		retvals[i] = retval
	}

	return retvals, nil
}

func Split1DArrayToMultiDArray[T any](array1d []T, firstShape int, secondShape int) [][]T {
	if len(array1d) != secondShape*firstShape {
		ctx := context.Background()
		log.Errorf(ctx, "维度不一致")
	}
	return lo.Chunk(array1d, secondShape)
}
