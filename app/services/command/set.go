package command

import (
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

// EX seconds -- Set the specified expire time, in seconds (a positive integer).
// PX milliseconds -- Set the specified expire time, in milliseconds (a positive integer).
// EXAT timestamp-seconds -- Set the specified Unix time at which the key will expire, in seconds (a positive integer).
// PXAT timestamp-milliseconds -- Set the specified Unix time at which the key will expire, in milliseconds (a positive integer).
// NX -- Only set the key if it does not already exist.
// XX -- Only set the key if it already exists.
// KEEPTTL -- Retain the time to live associated with the key.
// GET -- Return the old string stored at key, or nil if key did not exist. An error is returned and SET aborted if the value stored at key is not a string.
func (cs *Service) HandleSetCommand(w *resp.Writer, r *resp.Request) {
	if !argLenIsOneOf(w, r, 2, 3, 4) {
		return
	}

	if len(r.Args) == 2 {
		cs.values[r.Args[0]] = Value{data: r.Args[1]}
		w.SimpleString("OK")
		return
	}

	opt := strings.ToLower(r.Args[2])

	if opt == "ex" {
		if !argLenIs(w, r, 4) {
			return
		}

		secs, err := strconv.Atoi(r.Args[3])
		if err != nil {
			w.SimpleError("ERR", "value is not an integer or out of range")
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1], expiresAt: time.Now().Add(time.Duration(secs) * time.Second)}
		w.SimpleString("OK")
		return
	}

	if opt == "exat" {
		if !argLenIs(w, r, 4) {
			return
		}

		ts, err := strconv.Atoi(r.Args[3])
		if err != nil {
			w.SimpleError("ERR", "value is not an integer or out of range")
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1], expiresAt: time.Unix(int64(ts), 0)}
		w.SimpleString("OK")
		return
	}

	if opt == "px" {
		if !argLenIs(w, r, 4) {
			return
		}

		secs, err := strconv.Atoi(r.Args[3])
		if err != nil {
			w.SimpleError("ERR", "value is not an integer or out of range")
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1], expiresAt: time.Now().Add(time.Duration(secs) * time.Millisecond)}
		w.SimpleString("OK")
		return
	}

	if opt == "pxat" {
		if !argLenIs(w, r, 4) {
			return
		}

		ts, err := strconv.Atoi(r.Args[3])
		if err != nil {
			w.SimpleError("ERR", "value is not an integer or out of range")
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1], expiresAt: time.UnixMilli(int64(ts))}
		w.SimpleString("OK")
		return
	}

	if opt == "nx" {
		if !argLenIs(w, r, 3) {
			return
		}
		_, ok := cs.values[r.Args[0]]
		if !ok {
			cs.values[r.Args[0]] = Value{data: r.Args[1]}
			w.SimpleString("OK")
			return
		}
		w.NullBulk()
		return
	}

	if opt == "xx" {
		if !argLenIs(w, r, 3) {
			return
		}
		_, ok := cs.values[r.Args[0]]
		if !ok {
			w.NullBulk()
			return
		}
		cs.values[r.Args[0]] = Value{data: r.Args[1]}
		w.SimpleString("OK")
		return
	}

	if opt == "keepttl" {
		if !argLenIs(w, r, 3) {
			return
		}
		val, ok := cs.values[r.Args[0]]
		if !ok {
			cs.values[r.Args[0]] = Value{data: r.Args[1]}
			w.SimpleString("OK")
			return
		}

		if val.isExpired() {
			cs.values[r.Args[0]] = Value{data: r.Args[1]}
			w.SimpleString("OK")
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1], expiresAt: val.expiresAt}
		w.SimpleString("OK")
		return
	}

	if opt == "get" {
		if !argLenIs(w, r, 3) {
			return
		}
		val, ok := cs.values[r.Args[0]]
		if !ok {
			cs.values[r.Args[0]] = Value{data: r.Args[1]}
			w.NullBulk()
			return
		}

		if val.isExpired() {
			cs.values[r.Args[0]] = Value{data: r.Args[1]}
			w.NullBulk()
			return
		}

		cs.values[r.Args[0]] = Value{data: r.Args[1]}
		w.BulkString(val.data)
		return
	}
}
