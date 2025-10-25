package resp

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"

	"go.uber.org/zap"
)

// RESP data type   Category   First byte
// Simple strings   Simple     +
// Simple Errors    Simple     -
// Integers         Simple     :
// Bulk strings     Aggregate  $
// Arrays           Aggregate  *
// Nulls            Simple     _
// Booleans         Simple     #
// Doubles          Simple     ,
// Big numbers      Simple     (
// Bulk errors      Aggregate  !
// Verbatim strings Aggregate  =
// Maps             Aggregate  % 
// Attributes       Aggregate  |
// Sets             Aggregate  ~
// Pushes           Aggregate  >
type RespType int

const (
	InvalidType RespType = iota
	SimpleString
	SimpleError
	Integer
	BulkString
	Array
)

type RespCat int

const (
	InvalidCat RespCat = iota
	Aggregate
	Simple
)

func (typ RespType) GetCat() RespCat {
	switch typ {
	case SimpleString, SimpleError, Integer:
		return Simple
	case BulkString, Array:
		return Aggregate
	default:
		return InvalidCat
	}
}

// EXAMPLE:
// *1\r\n$4\r\nPING\r\n
type Parser struct {
	conn   net.Conn
	reader *bufio.Reader
	logger *zap.SugaredLogger
}

func NewParser(conn net.Conn) *Parser {
	logger, err := zap.NewDevelopment()
	if err != nil {
		panic("error setting up logger")
	}

	return &Parser{
		conn:   conn,
		reader: bufio.NewReader(conn),
		logger: logger.Sugar(),
	}
}

type Request struct {
	Command string
	Args    []string
	Conn    net.Conn
}

func (rp *Parser) ReadInput() (*Request, error) {
	msg, err := rp.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	if len(msg) < 1 {
		return nil, errors.New("message is empty")
	}

	typ := ReadType(msg)
	if typ != Array {
		if CheckPing(msg) {
			return &Request{Command: "ping"}, nil
		}
		return nil, fmt.Errorf("unknown command %s expecting array (*)", msg)
	}

	arrayLen, err := strconv.Atoi(msg[1 : len(msg)-2])
	if err != nil {
		return nil, err
	}

	if arrayLen == 0 {
		return &Request{}, nil
	}

	// At this point we're expecting a bulk string ($)
	bl, err := rp.ReadBulkLen()
	if err != nil {
		return nil, err
	}

	msg, err = rp.reader.ReadString('\n')
	if err != nil {
		return nil, err
	}

	if len(msg) <= 2 || len(msg)-2 != bl {
		return nil, fmt.Errorf("invalid cmd %s", msg)
	}

	if msg[len(msg)-2:] != "\r\n" {
		return nil, fmt.Errorf("invalid cmd %s", msg)
	}

	cmd := strings.ToLower(msg[:bl])

	args := []string{}
	for range arrayLen - 1 {
		bl, err = rp.ReadBulkLen()
		if err != nil {
			return nil, err
		}

		str, err := rp.reader.ReadString('\n')
		if err != nil {
			return nil, err
		}
		args = append(args, str[:bl])
	}

	return &Request{Command: cmd, Args: args, Conn: rp.conn}, nil
}

func (rp *Parser) ReadBulkLen() (int, error) {
	msg, err := rp.reader.ReadString('\n')
	if err != nil {
		return 0, err
	}

	typ := ReadType(msg)
	if typ != BulkString {
		return 0, fmt.Errorf("expecting bulk string got=%s", msg)
	}

	if len(msg) <= 3 {
		return 0, errors.New("invalid bulk length")
	}

	strLen, err := strconv.Atoi(msg[1 : len(msg)-2])
	if err != nil {
		return 0, err
	}

	return strLen, nil
}

func CheckPing(msg string) bool {
	switch strings.ToLower(msg) {
	case "ping\r\n":
		return true
	case "ping\n":
		return true
	}
	return false
}

func ReadType(msg string) RespType {
	switch msg[0] {
	case '*':
		return Array
	case '+':
		return SimpleString
	case '$':
		return BulkString
	default:
		return InvalidType
	}
}
