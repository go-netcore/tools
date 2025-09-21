package internal

import "github.com/go-netcore/cli"

type InitInvokerBuilder struct {
	_handler *InitHandler
}

func (t *InitInvokerBuilder) Ctor() {}

func (t *InitInvokerBuilder) Ctor4Handler(h *InitHandler) {
	t._handler = h
}

func (t *InitInvokerBuilder) Build() (string, cli.ICommandInvoker) {
	invoker := &cli.CommandInvoker[context]{}
	invoker.CtorHandler(t._handler)
	return "init", invoker
}
