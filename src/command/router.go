package command

import (
	"fmt"
	"strings"

	"github.com/tomkmangattu/myredis/src/resp"
)

type HandlerFunc func(args []resp.Value) resp.Value

type Router struct {
	handlers map[string]HandlerFunc
}

func NewRouter() *Router {
	r := &Router{
		handlers: make(map[string]HandlerFunc),
	}
	r.registerServerCommands()
	return r
}

func (r *Router) Register(name string, fn HandlerFunc) {
	r.handlers[strings.ToUpper(name)] = fn
}

func (r *Router) Execute(cmdArray resp.Value) resp.Value {
	if cmdArray.Type != resp.Array || len(cmdArray.Array) == 0 {
		return resp.ErrorVal("ERR invalid command format")
	}

	cmdName := strings.ToUpper(cmdArray.Array[0].Str)
	args := cmdArray.Array[1:]

	handler, ok := r.handlers[cmdName]
	if !ok {
		return resp.ErrorVal(fmt.Sprintf("ERR unknown command '%s'", cmdName))
	}

	return handler(args)
}
