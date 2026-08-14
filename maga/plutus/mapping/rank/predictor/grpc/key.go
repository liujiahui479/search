package grpc

func ArrayFloat64ConvertArrayFloat32(data []float64) []float32 {
	result := make([]float32, 0, len(data))
	for _, value := range data {
		result = append(result, float32(value))
	}
	return result
}

const PageSizeDefault = 100
