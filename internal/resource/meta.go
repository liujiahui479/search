package resource

type Meta interface {
	GenerateResource(name string, config map[string]string) (any, error)
}
