package tcprouter

import (
	"fmt"
	"io"
	"net"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

var logger = utils.MakeLogger()

type HandlerFunc func(*resp.Writer, *resp.Request)

type Router struct {
	handlers map[string]HandlerFunc
}

func NewRouter() *Router {
	return &Router{
		handlers: make(map[string]HandlerFunc),
	}
}

func (r *Router) Handle(command string, handler HandlerFunc) {
	r.handlers[command] = handler
}

func (r *Router) ServeConnection(conn net.Conn) {
	defer func() {
		err := conn.Close()
		if err != nil {
			logger.Errorw("Error closing connection", "error", err)
		}
	}()
	logger.Infow("Accepted connection", "conn", conn)

	parser := resp.NewParser(conn)
	writer := resp.NewWriter(conn)

	for {
		req, err := parser.ReadInput()
		if err != nil {
			if err == io.EOF {
				break
			}
			logger.Errorw("Error reading", "error", err)
			continue
		}

		// NOP command
		if req.Command == "" {
			continue
		}

		fn, ok := r.handlers[req.Command]
		if !ok {
			logger.Errorw("No matching handler", "command", req.Command)
			// (error) ERR unknown command 'seasdft', with args beginning with: 'test' '2' 'nx'
			errString := fmt.Sprintf("unknown command '%s', with args beginning with:", req.Command)
			for _, arg := range req.Args {
				errString += fmt.Sprintf(" '%s'", arg)
			}

			writer.SimpleError("ERR", errString)
			continue
		}

		logger.Infow(req.Command, "req", req)
		fn(writer, req)
	}
}
