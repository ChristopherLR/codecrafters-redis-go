package command

import "github.com/codecrafters-io/redis-starter-go/app/resp"

func (cs *Service) HandleRPushCommand(w *resp.Writer, r *resp.Request) {
	if !argLenLessThan(w, r, 2) {
		return
	}

	k := r.Args[0]

	lref, ok := cs.listVals[k]
	if !ok {
		lref = &[]string{}
		cs.listVals[k] = lref
	} 

	for i := range len(r.Args) - 1 {
		*lref = append(*lref, r.Args[i + 1])
	}
	

	w.Integer(len(*lref))
}
