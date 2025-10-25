package command

import "github.com/codecrafters-io/redis-starter-go/app/resp"

func (cs *Service) HandleEchoCommand(w *resp.Writer, r *resp.Request) {
	if !argLenIs(w, r, 1) {
		return
	}

	w.SimpleString(r.Args[0])
}

