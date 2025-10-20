package main

import (
	"bufio"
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

	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			if err != io.EOF {
				logger.Errorw("Error reading", "error", err)
			}
			break
		}

		logger.Infow("recv", "message", message)
		if message == "PING\r\n" {
			outputStr := "+PONG\r\n"
			_, err = conn.Write([]byte(outputStr))
			if err != nil {
				logger.Errorw("Error writing", "error", err)
				break
			}
		}
	}
}
