package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/tomkmangattu/myredis/src/resp"
	"github.com/tomkmangattu/myredis/src/store"
)

func (r *Router) registerStringCommands() {
	r.Register("SET", r.setCommand)
	r.Register("GET", r.getCommand)
}

// SET key value [EX seconds] [PX milliseconds] [NX|XX]
func (r *Router) setCommand(args []resp.Value) resp.Value {
	if len(args) < 2 {
		return resp.ErrorVal("ERR wrong number of arguments for 'set' command")
	}
	key := args[0].Str
	value := args[1].Str
	var expiry time.Duration
	nx := false
	xx := false

	i := 2
	for i < len(args) {
		flag := strings.ToUpper(args[i].Str)
		switch flag {
		case "EX":
			if i+1 >= len(args) {
				return resp.ErrorVal("ERR syntax error")
			}
			seconds, err := strconv.Atoi(args[i+1].Str)
			if err != nil || seconds <= 0 {
				return resp.ErrorVal("ERR invalid expire time in 'set' command")
			}
			expiry = time.Duration(seconds) * time.Second
			i += 2
		case "PX":
			if i+1 >= len(args) {
				return resp.ErrorVal("ERR syntax error")
			}
			milliseconds, err := strconv.Atoi(args[i+1].Str)
			if err != nil || milliseconds <= 0 {
				return resp.ErrorVal("ERR invalid expire time in 'set' command")
			}
			expiry = time.Duration(milliseconds) * time.Millisecond
			i += 2
		case "NX":
			nx = true
			i++
		case "XX":
			xx = true
			i++
		default:
			return resp.ErrorVal("ERR syntax error")
		}
	}

	// NX : only set if key does not exist
	if nx {
		if r.store.Exists(key) > 0 {
			return resp.NullVal()
		}
	}

	// XX : only set if key already exists
	if xx {
		if r.store.Exists(key) == 0 {
			return resp.NullVal()
		}
	}

	if expiry > 0 {
		r.store.SetWithExpiry(key, value, expiry)
	} else {
		r.store.Set(key, value)
	}
	return resp.StringVal("OK")
}

func (r *Router) getCommand(args []resp.Value) resp.Value {
	if len(args) != 1 {
		return resp.ErrorVal("ERR wrong number of arguments for 'get' command")
	}
	entry := r.store.GetEntry(args[0].Str)
	if entry == nil {
		return resp.NullVal()
	}
	if entry.Type != store.STRING {
		return resp.ErrorVal("WRONGTYPE Operation against a key holding the wrong kind of value")
	}
	return resp.BulkStringVal(entry.Value.(string))
}
