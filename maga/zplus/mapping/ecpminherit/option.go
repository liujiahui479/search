package ecpminherit

type Option func(opts *options)

type options struct {
	fn GetNeedInheritItemsFunc
}

func newOptions() *options {
	return &options{}
}

func WithGetNeedInheritItemsFunc(fn GetNeedInheritItemsFunc) Option {
	return func(opts *options) {
		opts.fn = fn
	}
}
