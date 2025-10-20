package main

import (
	"fmt"
	"net"
	"os"

	"go.uber.org/zap"
)

// Ensures gofmt doesn't remove the "net" and "os" imports in stage 1 (feel free to remove this!)
var (
	_ = net.Listen
	_ = os.Exit
)

func makeLogger() *zap.SugaredLogger {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic(err)
	}
	return logger.Sugar()
}

func main() {
	logger := makeLogger()

	// You can use print statements as follows for debugging, they'll be visible when running tests.
	logger.Info("Logs from your program will appear here!")

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		logger.Error("Failed to bind to port 6379")
		os.Exit(1)
	}

	conn, err := l.Accept()
	if err != nil {
		logger.Errorw("Error accepting connection", "error", err)
		os.Exit(1)
	}
	logger.Infow("Accepted connection", "conn", conn)

	logger.Infow("Starting loop", "addr", l.Addr())
	for {
		var data []byte
		n, err := conn.Read(data)
		if err != nil {
			logger.Errorw("Error reading", "error", err)
			os.Exit(1)
		}
		fmt.Println(n, string(data))

		outputStr := "+PONG\r\n"
		logger.Info("writing", outputStr)
		n, err = conn.Write([]byte(outputStr))
		if err != nil {
			fmt.Println("Error writing: ", err.Error())
			os.Exit(1)
		}

		fmt.Println(n)
	}
}
