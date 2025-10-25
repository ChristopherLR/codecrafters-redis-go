package command

import "github.com/codecrafters-io/redis-starter-go/app/resp"

func (cs *Service) HandleGetCommand(w *resp.Writer, r *resp.Request) {
	if !argLenIs(w, r, 1) {
		return
	}

	val, ok := cs.values[r.Args[0]]
	if !ok {
		w.NullBulk()
		return
	}

	if val.isExpired() {
		delete(cs.values, r.Args[0])
		w.NullBulk()
		return
	}

	w.BulkString(val.data)
}
