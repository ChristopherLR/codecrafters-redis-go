package main

import (
	"io"
	"net"
	"os"

	"go.uber.org/zap"
)

func makeLogger() *zap.SugaredLogger {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	return logger.Sugar()
}

var logger = makeLogger()

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	logger.Info("Logs from your program will appear here!")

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
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer func() {
		err := conn.Close()
		if err != nil {
			logger.Errorw("Error closing connection", "error", err)
		}
	}()
	logger.Infow("Accepted connection", "conn", conn)

	parser := NewRespParser(conn)

	for {
		cmd, err := parser.ReadInput()
		if err != nil {
			if err != io.EOF {
				logger.Errorw("Error reading", "error", err)
			}
			break
		}

		n, err := cmd.Execute(conn)
		if err != nil {
			logger.Errorw("Error executing command", "command", cmd.String(), "error", err)
		}
		logger.Infow("Executed command", "command", cmd.String(), "n", n)
	}
}
