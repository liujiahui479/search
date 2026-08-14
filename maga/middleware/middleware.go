package middleware

type GenerateParent func(name string, config map[string]string, process any) (any, error)
