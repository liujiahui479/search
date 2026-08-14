package resource

type Resource interface {
	GenerateResource(name string, config map[string]string) (any, error)
}
