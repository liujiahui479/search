package kv

type Meta interface {
	InitKV(config map[string]string) (any, error)
}
