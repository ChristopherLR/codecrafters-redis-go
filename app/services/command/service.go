package command

import (
	"fmt"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

var logger = utils.MakeLogger()

type Value struct {
	data      string
	expiresAt time.Time
}

func (v *Value) isExpired() bool {
	if v.expiresAt.IsZero() {
		return false
	}
	return time.Now().After(v.expiresAt)
}

type Service struct {
	values   map[string]Value
	listVals map[string]*[]string
}

func NewCommandService() *Service {
	return &Service{
		values: make(map[string]Value),
		listVals: make(map[string]*[]string),
	}
}

func argLenIs(w *resp.Writer, r *resp.Request, expected int) bool {
	if len(r.Args) < expected {
		logger.Warnw("not enough args", "req", r)
		w.SimpleError("ERR", fmt.Sprintf("wrong number of arguments for '%s' command", r.Command))
		return false
	}

	if len(r.Args) > expected {
		logger.Warnw("too many args", "req", r)
		w.SimpleError("ERR", fmt.Sprintf("wrong number of arguments for '%s' command", r.Command))
		return false
	}

	return true
}

func argLenIsOneOf(w *resp.Writer, r *resp.Request, expected ...int) bool {
	isOneOf := false
	argLen := len(r.Args)

	for _, e := range expected {
		if argLen == e {
			isOneOf = true
		}
	}

	if !isOneOf {
		logger.Warnw("not enough args", "req", r, "len", argLen, "expected", expected)
		w.SimpleError("ERR", fmt.Sprintf("wrong number of arguments for '%s' command", r.Command))
		return false
	}

	return true
}


func argLenLessThan(w *resp.Writer, r *resp.Request, expected int) bool {
	if len(r.Args) < expected {
		logger.Warnw("not enough args", "req", r)
		w.SimpleError("ERR", fmt.Sprintf("wrong number of arguments for '%s' command", r.Command))
		return false
	}

	return true
}
