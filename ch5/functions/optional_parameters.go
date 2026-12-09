package functions

type FuncOpts struct {
	Name string
	Age  int
}

// DoStuff shows us how to circumvent lack of optional function parameters
func DoStuff(options FuncOpts) FuncOpts {
	return options
}
