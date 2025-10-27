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

func (w *Writer) SimpleString(msg string) {
	outputStr := "+" + msg + "\r\n"
	_, err := w.conn.Write([]byte(outputStr))
	if err != nil {
		logger.Errorw("Error writing simple string", "error", err)
	}
}

func (w *Writer) BulkString(msg string) {
	outputStr := "$" + strconv.Itoa(len(msg)) + "\r\n"
	outputStr += msg + "\r\n"
	_, err := w.conn.Write([]byte(outputStr))
	if err != nil {
		logger.Errorw("Error writing bulk string", "error", err)
	}
}

func (w *Writer) NullBulk() {
	_, err := w.conn.Write([]byte("$-1\r\n"))
	if err != nil {
		logger.Errorw("Error writing null bulk", "error", err)
	}
}

func (w *Writer) SimpleError(prefix, msg string) {
	outputStr := "-" + prefix + " " + msg + "\r\n"
	_, err := w.conn.Write([]byte(outputStr))
	if err != nil {
		logger.Errorw("Error writing simple error", "error", err)
	}
}

func (w *Writer) Integer(v int) {
	outputStr := ":" + strconv.Itoa(v) + "\r\n"
	_, err := w.conn.Write([]byte(outputStr))
	if err != nil {
		logger.Errorw("Error writing simple error", "error", err)
	}
}
