package internal

import "github.com/go-netcore/clix"

type InitInvokerBuilder struct {
	_handler *InitHandler
}

func (t *InitInvokerBuilder) Ctor() {}

func (t *InitInvokerBuilder) Ctor4Handler(h *InitHandler) {
	t._handler = h
}

func (t *InitInvokerBuilder) Build() (string, clix.ICommandInvoker) {
	invoker := &clix.CommandInvoker[context]{}
	invoker.CtorHandler(t._handler)
	return "init", invoker
}
