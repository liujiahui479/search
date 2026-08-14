package model

import "os"

const (
	EnvTypePre          = "pre"
	ZaeEnvType          = "ZAE_ENV_TYPE"
	ZaeDebugContainerID = "ZAE_DEBUG_CONTAINER_ID"
)

func IsPre() bool {
	return os.Getenv(ZaeEnvType) == EnvTypePre
}

func InDebugContainer() bool {
	return os.Getenv(ZaeDebugContainerID) != ""
}
