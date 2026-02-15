package command

import (
	"fmt"
	"strings"

	"github.com/tomkmangattu/myredis/src/resp"
	"github.com/tomkmangattu/myredis/src/store"
)

type HandlerFunc func(args []resp.Value) resp.Value

type Router struct {
	handlers map[string]HandlerFunc
	store    *store.Store
}

func NewRouter() *Router {
	r := &Router{
		handlers: make(map[string]HandlerFunc),
		store:    store.New(),
	}
	r.registerServerCommands()
	r.registerStringCommands()
	// r.registerKeyCommands()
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
