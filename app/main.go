package main

import (
	"net"
	"os"

	"github.com/codecrafters-io/redis-starter-go/app/services/command"
	"github.com/codecrafters-io/redis-starter-go/app/tcprouter"
	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

var logger = utils.MakeLogger()


func main() {
	service := command.NewCommandService()
	router := tcprouter.NewRouter()

	router.Handle("ping", service.HandlePingCommand)
	router.Handle("echo", service.HandleEchoCommand)
	router.Handle("set", service.HandleSetCommand)
	router.Handle("get", service.HandleGetCommand)
	router.Handle("rpush", service.HandleRPushCommand)
	router.Handle("lrange", service.HandleLRangeCommand)

	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	defer func() {
		err := listener.Close()
		if err != nil {
			logger.Errorw("Error closing listener", "error", err)
		}
	}()

	if err != nil {
		logger.Error("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, err := listener.Accept()
		if err != nil {
			logger.Errorw("Error accepting connection", "error", err)
			continue
		}
		go router.ServeConnection(conn)
	}
}
