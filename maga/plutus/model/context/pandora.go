package context

func PlutusContext(pandora any) *Context {
	return pandora.(*Context)
}
