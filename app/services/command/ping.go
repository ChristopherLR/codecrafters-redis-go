package command

import (
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func (cs *Service) HandlePingCommand(w *resp.Writer, r *resp.Request) {
	w.SimpleString("PONG")
}
