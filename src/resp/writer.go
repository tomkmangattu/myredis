package resp

import (
	"bufio"
	"fmt"
	"strconv"
)

type Writer struct {
	writer *bufio.Writer
}

func NewWriter(w *bufio.Writer) *Writer {
	return &Writer{writer: w}
}

func (w *Writer) Write(v Value) error {
	switch v.Type {
	case SimpleString:
		return w.writeSimpleString(v.Str)
	case Error:
		return w.writeError(v.Str)
	case Integer:
		return w.writeInteger(v.Num)
	case BulkString:
		if v.IsNull {
			return w.writeNullBulkString()
		}
		return w.writeBulkString(v.Str)
	case Array:
		if v.IsNull {
			return w.writeNullArray()
		}
		return w.writeArray(v.Array)
	default:
		return fmt.Errorf("unknown RESP type: %q", string(v.Type))
	}
}

func (w *Writer) Flush() error {
	return w.writer.Flush()
}

func (w *Writer) writeRaw(s string) error {
	_, err := w.writer.WriteString(s)
	return err
}

func (w *Writer) writeSimpleString(s string) error {
	return w.writeRaw("+" + s + "\r\n")
}

func (w *Writer) writeError(s string) error {
	return w.writeRaw("-" + s + "\r\n")
}

func (w *Writer) writeInteger(n int) error {
	return w.writeRaw(":" + strconv.Itoa(n) + "\r\n")
}

func (w *Writer) writeBulkString(s string) error {
	return w.writeRaw("$" + strconv.Itoa(len(s)) + "\r\n" + s + "\r\n")
}

func (w *Writer) writeNullBulkString() error {
	return w.writeRaw("$-1\r\n")
}

func (w *Writer) writeArray(items []Value) error {
	if err := w.writeRaw("*" + strconv.Itoa(len(items)) + "\r\n"); err != nil {
		return err
	}
	for _, item := range items {
		if err := w.Write(item); err != nil {
			return err
		}
	}
	return nil
}

func (w *Writer) writeNullArray() error {
	return w.writeRaw("*-1\r\n")
}

func StringVal(s string) Value {
	return Value{Type: SimpleString, Str: s}
}

func ErrorVal(s string) Value {
	return Value{Type: Error, Str: s}
}

func IntegerVal(n int) Value {
	return Value{Type: Integer, Num: n}
}

func BulkStringVal(s string) Value {
	return Value{Type: BulkString, Str: s}
}

func NullVal() Value {
	return Value{Type: BulkString, IsNull: true}
}

func ArrayVal(items []Value) Value {
	return Value{Type: Array, Array: items}
}
