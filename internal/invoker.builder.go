package internal

import (
	"github.com/go-netcore/clix"
	"github.com/go-netcore/core"
)

type InitInvokerBuilder struct {
	_handler *InitHandler
}

func (t *InitInvokerBuilder) Ctor() {}

func (t *InitInvokerBuilder) Ctor4Handler(h *InitHandler) {
	t._handler = h
}

func (t *InitInvokerBuilder) Build() (string, clix.ICommandInvoker) {
	invoker := core.New[*clix.CommandInvoker[context]](t._handler)
	return "init", invoker
}
