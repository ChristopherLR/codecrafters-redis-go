package main

import (
	"net"
	"strconv"
)

type RedisCommand interface {
	reqArgs() int
	addArgs(args ...string)
	String() string
	Execute(conn net.Conn) (int, error)
}

type PingCmd struct{}

func (pc *PingCmd) reqArgs() int           { return 0 }
func (pc *PingCmd) String() string         { return "ping" }
func (pc *PingCmd) addArgs(args ...string) {}
func (pc *PingCmd) Execute(conn net.Conn) (int, error) {
	outputStr := "+PONG\r\n"
	return conn.Write([]byte(outputStr))
}

type EchoCmd struct {
	toEcho string
}

func (ec *EchoCmd) reqArgs() int   { return 1 }
func (ec *EchoCmd) String() string { return "echo" }
func (ec *EchoCmd) addArgs(args ...string) {
	for _, arg := range args {
		ec.toEcho = arg
	}
}

func (ec *EchoCmd) Execute(conn net.Conn) (int, error) {
	outputStr := "$" + strconv.Itoa(len(ec.toEcho)) + "\r\n"
	outputStr += ec.toEcho + "\r\n"
	return conn.Write([]byte(outputStr))
}

type NopCmd struct{}

func (nc *NopCmd) reqArgs() int                       { return 0 }
func (nc *NopCmd) String() string                     { return "nop" }
func (nc *NopCmd) addArgs(args ...string)             {}
func (nc *NopCmd) Execute(conn net.Conn) (int, error) { return 0, nil }
