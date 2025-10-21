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

type NopCmd struct{}

func (nc *NopCmd) reqArgs() int                       { return 0 }
func (nc *NopCmd) String() string                     { return "nop" }
func (nc *NopCmd) addArgs(args ...string)             {}
func (nc *NopCmd) Execute(conn net.Conn) (int, error) { return 0, nil }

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

var globalState = map[string]string{}

type SetKeyCmd struct {
	key string
	val string
}

func (sc *SetKeyCmd) reqArgs() int   { return 2 }
func (sc *SetKeyCmd) String() string { return "set" }
func (sc *SetKeyCmd) addArgs(args ...string) {
	sc.key = args[0]
	sc.val = args[1]
}

func (sc *SetKeyCmd) Execute(conn net.Conn) (int, error) {
	globalState[sc.key] = sc.val
	outputStr := "+OK\r\n"
	return conn.Write([]byte(outputStr))
}

type GetKeyCmd struct {
	key string
}

func (gc *GetKeyCmd) reqArgs() int   { return 1 }
func (gc *GetKeyCmd) String() string { return "get" }
func (gc *GetKeyCmd) addArgs(args ...string) {
	gc.key = args[0]
}

func (gc *GetKeyCmd) Execute(conn net.Conn) (int, error) {
	val, ok := globalState[gc.key]
	if !ok {
		return conn.Write([]byte("$-1\r\n"))
	}
	outputStr := "$" + strconv.Itoa(len(val)) + "\r\n"
	outputStr += val + "\r\n"
	return conn.Write([]byte(outputStr))
}
