package option

type Resource[T any] struct {
	Name    string `yaml:"name" validate:"required"`
	Driver  string `yaml:"driver"`
	Options T      `yaml:"options"`
}
