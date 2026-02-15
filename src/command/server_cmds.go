package command

import "github.com/tomkmangattu/myredis/src/resp"

func (r *Router) registerServerCommands() {
	r.Register("PING", pingCommand)
	r.Register("ECHO", echoCommand)
	r.Register("COMMAND", commandCommand)
}

func pingCommand(args []resp.Value) resp.Value {
	if len(args) == 0 {
		return resp.StringVal("PONG")
	}
	return resp.BulkStringVal(args[0].Str)
}

func echoCommand(args []resp.Value) resp.Value {
	if len(args) != 1 {
		return resp.ErrorVal("ERR wrong number of arguments for 'echo' command")
	}
	return resp.BulkStringVal(args[0].Str)
}

func commandCommand(args []resp.Value) resp.Value {
	// Stub — redis-cli sends COMMAND DOCS on connect.
	return resp.ArrayVal([]resp.Value{})
}
