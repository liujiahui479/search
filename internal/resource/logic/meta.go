package logic

type Meta interface {
	InitLogic(name string, config map[string]string) (any, error)
}

func NewInitLogic(name string, config map[string]string, meta any) (any, error) {
	newLogic, err := meta.(Meta).InitLogic(name, config)
	return newLogic, err
}
