package command

import (
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

/*
	If the list doesn't exist, an empty array is returned.
	If the start index is greater than or equal to the list's length, an empty array is returned.
	If the stop index is greater than or equal to the list's length, the stop index is treated as the last element.
	If the start index is greater than the stop index, an empty array is returned.
*/

func (cs *Service) HandleLRangeCommand(w *resp.Writer, r *resp.Request) {
	if !argLenIs(w, r, 3) {
		return
	}

	k, start, stop := r.Args[0], r.Args[1], r.Args[2]

	startVal, err := strconv.Atoi(start)
	if err != nil {
		w.SimpleError("ERR", "value is not an integer or out of range")
		return
	}

	stopVal, err := strconv.Atoi(stop)
	if err != nil {
		w.SimpleError("ERR", "value is not an integer or out of range")
		return
	}

	if startVal > stopVal{
		logger.Warn("start val > stop val")
		w.Array()
		return
	}

	lref, ok := cs.listVals[k]
	if !ok {
		logger.Warnw("key not in list", "key", k)
		w.Array()
		return
	}

	if startVal >= len(*lref) {
		logger.Warnw("start val greater than list len", "listlen", len(*lref))
		w.Array()
		return
	}

	if stopVal >= len(*lref) - 1 {
		stopVal = len(*lref) - 1
	}

	var rvals []string
	for i := startVal; i <= stopVal; i++ {
		rvals = append(rvals, (*lref)[i])
	}

	w.Array(rvals...)
}
