package style

import "strings"

type Param string

const (
	Int             Param = "int"
	Float           Param = "float"
	String          Param = "string"
	Boolean         Param = "boolean"
	Duration        Param = "duration"
	StringArray     Param = "[]string"
	FloatArray      Param = "[]float"
	IntArray        Param = "[]int"
	StringIntMap    Param = "map[string]int"
	StringStringMap Param = "map[string]string"
	StringFloatMap  Param = "map[string]float"
	ResourceType    Param = "resource"
	Stage           Param = "stage"
	ClassType       Param = "class"
	OneTypeAPP      Param = "oneTypeAPP"
	OneTypeName     Param = "oneTypeName"
	CacheConf       Param = "cacheConf"
	AbParams        Param = "[]AbParam"
)

func ParseStyleParam(typeName string) Param {
	switch {
	case isInteger(typeName):
		return Int
	case isFloat(typeName):
		return Float
	case isString(typeName):
		return String
	case isBool(typeName):
		return Boolean
	case isDuration(typeName):
		return Duration
	case isStringSlice(typeName):
		return StringArray
	case isFloatSlice(typeName):
		return FloatArray
	case isIntSlice(typeName):
		return IntArray
	case isStringIntMap(typeName):
		return StringIntMap
	case isStringStringMap(typeName):
		return StringStringMap
	case isStringFloatMap(typeName):
		return StringFloatMap
	case isAbParamSlice(typeName):
		return AbParams
	case isCacheConf(typeName):
		return CacheConf
	default:
		return ResourceType
	}
}

func isInteger(typeName string) bool {
	return typeName == "int" || typeName == "int8" || typeName == "int16" ||
		typeName == "int32" || typeName == "int64" || typeName == "uint" ||
		typeName == "uint8" || typeName == "uint16" || typeName == "uint32" ||
		typeName == "uint64" || typeName == "uintptr" || typeName == "byte" ||
		typeName == "rune"
}

func isFloat(typeName string) bool {
	return typeName == "float32" || typeName == "float64"
}

func isString(typeName string) bool {
	return typeName == "string"
}

func isBool(typeName string) bool {
	return typeName == "bool"
}

func isDuration(typeName string) bool {
	return typeName == "time.Duration"
}

func isStringSlice(typeName string) bool {
	return typeName == "[]string"
}

func isFloatSlice(typeName string) bool {
	return typeName == "[]float32" || typeName == "[]float64"
}

func isIntSlice(typeName string) bool {
	return typeName == "[]int" || typeName == "[]int8" || typeName == "[]int16" ||
		typeName == "[]int32" || typeName == "[]int64" ||
		typeName == "[]uint" || typeName == "[]uint8" ||
		typeName == "[]uint16" || typeName == "[]uint32" || typeName == "[]uint64"
}

func isStringIntMap(typeName string) bool {
	return typeName == "map[string]int" || typeName == "map[string]int8" ||
		typeName == "map[string]int16" || typeName == "map[string]int32" ||
		typeName == "map[string]int64" || typeName == "map[string]uint" ||
		typeName == "map[string]uint8" || typeName == "map[string]uint16" ||
		typeName == "map[string]uint32" || typeName == "map[string]uint64"
}

func isStringStringMap(typeName string) bool {
	return typeName == "map[string]string"
}

func isStringFloatMap(typeName string) bool {
	return typeName == "map[string]float32" || typeName == "map[string]float64"
}

func isAbParamSlice(typeName string) bool {
	return typeName == "[]AbParam"
}

func isCacheConf(typeName string) bool {
	return strings.HasSuffix(typeName, ".Cache")
}

type Resource string

const (
	Redis         Resource = "redis"
	Kafka         Resource = "kafka"
	Database      Resource = "database"
	RPCThrift     Resource = "rpc_thrift"
	RPCGRPC       Resource = "rpc_grpc"
	HTTP          Resource = "http"
	KV            Resource = "kv"
	KafkaConsumer Resource = "kafka_consumer"
	KafkaProducer Resource = "kafka_producer"
)

type Logic string

const (
	BaseLogic Logic = "logic"
	Recall    Logic = "recall"
	Feature   Logic = "feature"
	User      Logic = "user"
	Rank      Logic = "rank"
	Filter    Logic = "filter"
	Merge     Logic = "merge"
	Split     Logic = "split"
	Mapping   Logic = "mapping"
	Fill      Logic = "fill"
)

var LogicTypeList = []Logic{Recall, Feature, User, Rank, Filter, Merge, Split, Mapping, Fill}
var ResourceTypeList = []Resource{Redis, Database, RPCThrift, RPCGRPC, HTTP, KV, KafkaConsumer, KafkaProducer}
var StyleTypeList = []Param{
	Int, Float, String, Boolean, Duration,
	StringArray, FloatArray, IntArray,
	StringIntMap, StringStringMap, StringFloatMap,
	ResourceType, Stage, ClassType, OneTypeAPP, OneTypeName, CacheConf, AbParams,
}

func GetLogicType(logicType string) Logic {
	for _, l := range LogicTypeList {
		if string(l) == logicType {
			return l
		}
	}
	return BaseLogic
}
