package command

import (
	"fmt"
	"runtime"
	"time"

	"github.com/tomkmangattu/myredis/src/resp"
)

func (r *Router) registerServerCommands() {
	r.Register("PING", pingCommand)
	r.Register("ECHO", echoCommand)
	r.Register("COMMAND", commandCommand)
	r.Register("INFO", r.infoCommand)
	r.Register("DBSIZE", r.dbSizeCommand)
	r.Register("FLUSHDB", r.flushDBCommand)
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

func (r *Router) dbSizeCommand(args []resp.Value) resp.Value {
	// Stub — we don't have a real database yet.
	return resp.IntegerVal(r.store.DBSize())
}

func (r *Router) flushDBCommand(args []resp.Value) resp.Value {
	r.store.FlushDB()
	return resp.StringVal("OK")
}

func (r *Router) infoCommand(args []resp.Value) resp.Value {
	info := fmt.Sprintf(
		"# Server\r\nredis_version:0.1.0\r\ngo_version:%s\r\nos:%s\r\n"+
			"# Keyspace\r\ndb0:keys=%d\r\n"+
			"# Stats\r\nuptime_in_seconds:0\r\n",
		runtime.Version(),
		runtime.GOOS,
		r.store.DBSize(),
	)
	_ = time.Now()
	return resp.BulkStringVal(info)
}
