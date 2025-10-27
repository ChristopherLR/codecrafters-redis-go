package resp

import (
	"net"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/utils"
)

var logger = utils.MakeLogger()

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

type Writer struct {
	conn net.Conn
}

func NewWriter(conn net.Conn) *Writer {
	return &Writer{
		conn: conn,
	}
}

func (w *Writer) Write(msg string) {
	_, err := w.conn.Write([]byte(msg))
	if err != nil {
		logger.Errorw("Error writing simple string", "error", err)
	}
}

func (w *Writer) SimpleString(msg string) {
	outputStr := "+" + msg + "\r\n"
	w.Write(outputStr)
}

func (w *Writer) BulkString(msg string) {
	outputStr := "$" + strconv.Itoa(len(msg)) + "\r\n"
	outputStr += msg + "\r\n"
	w.Write(outputStr)
}

func (w *Writer) NullBulk() {
	w.Write("$-1\r\n")
}

func (w *Writer) SimpleError(prefix, msg string) {
	outputStr := "-" + prefix + " " + msg + "\r\n"
	w.Write(outputStr)
}

func (w *Writer) Integer(v int) {
	outputStr := ":" + strconv.Itoa(v) + "\r\n"
	w.Write(outputStr)
}

func (w *Writer) Array(args... string) {
	outputStr := "*" + strconv.Itoa(len(args)) + "\r\n"
	for _, val := range args {
		outputStr += "$" + strconv.Itoa(len(val)) + "\r\n"
		outputStr += val + "\r\n"
	}
	w.Write(outputStr)
}
