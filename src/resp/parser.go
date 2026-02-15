package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

type Type byte // data type of RESP value

const (
	SimpleString Type = '+'
	Error        Type = '-'
	Integer      Type = ':'
	BulkString   Type = '$'
	Array        Type = '*'
)

type Value struct {
	Type   Type
	Str    string
	Num    int
	Array  []Value
	IsNull bool
}

type Parser struct {
	reader *bufio.Reader
}

func NewParser(rd *bufio.Reader) *Parser {
	return &Parser{reader: rd}
}

// Read reads the next RESP value from the input stream and returns it as a Value struct.
func (p *Parser) Read() (Value, error) {
	firstByte, err := p.reader.Peek(1)
	if err != nil {
		return Value{}, err
	}

	switch Type(firstByte[0]) {
	case SimpleString, Error, Integer, BulkString, Array:
		return p.readRESP()
	default:
		return p.readInline()
	}
}

// reads a single RESP value based on the first byte type indicator
func (p *Parser) readRESP() (Value, error) {
	b, err := p.reader.ReadByte()
	if err != nil {
		return Value{}, err
	}

	switch Type(b) {
	case SimpleString:
		return p.readSimpleString()
	case Error:
		return p.readError()
	case Integer:
		return p.readInteger()
	case BulkString:
		return p.readBulkString()
	case Array:
		return p.readArray()
	default:
		return Value{}, fmt.Errorf("unknown RESP type: %q", string(b))
	}
}

// reads until the next newline character
func (p *Parser) readLine() (string, error) {
	line, err := p.reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	line = strings.TrimSuffix(line, "\r\n")
	line = strings.TrimSuffix(line, "\n")
	return line, nil
}

// +<string>\r\n
func (p *Parser) readSimpleString() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: SimpleString, Str: line}, nil
}

// -<error messsage>\r\n
func (p *Parser) readError() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	return Value{Type: Error, Str: line}, nil
}

// :<number>\r\n
func (p *Parser) readInteger() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}
	n, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, fmt.Errorf("invalid integer: %q", line)
	}
	return Value{Type: Integer, Num: n}, nil
}

// $<length>\r\n<string data>\r\n
// $-1\r\n represents a null bulk string
func (p *Parser) readBulkString() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}

	length, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, fmt.Errorf("invalid bulk string length: %q", line)
	}

	// null bulk string
	if length == -1 {
		return Value{Type: BulkString, IsNull: true}, nil
	}

	if length < 0 {
		return Value{}, fmt.Errorf("invalid bulk string length: %d", length)
	}

	buf := make([]byte, length+2) // +2 for \r\n
	if _, err := io.ReadFull(p.reader, buf); err != nil {
		return Value{}, fmt.Errorf("failed to read bulk string data: %w", err)
	}
	return Value{Type: BulkString, Str: string(buf[:length])}, nil
}

// *<number of items>\r\n<item1><item2>...<itemN>
// *-1\r\n represents a null array
func (p *Parser) readArray() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}

	count, err := strconv.Atoi(line)
	if err != nil {
		return Value{}, fmt.Errorf("invalid array length: %q", line)
	}

	// null array
	if count == -1 {
		return Value{Type: Array, IsNull: true}, nil
	}

	if count < 0 {
		return Value{}, fmt.Errorf("invalid array length: %d", count)
	}

	items := make([]Value, count)
	for i := 0; i < count; i++ {
		val, err := p.readRESP()
		if err != nil {
			return Value{}, fmt.Errorf("failed to read array item %d: %w", i, err)
		}
		items[i] = val
	}
	return Value{Type: Array, Array: items}, nil
}

// reads inline commands
func (p *Parser) readInline() (Value, error) {
	line, err := p.readLine()
	if err != nil {
		return Value{}, err
	}

	line = strings.TrimSpace(line)
	if line == "" {
		return Value{}, fmt.Errorf("empty line command")
	}

	parts := strings.Fields(line)
	items := make([]Value, len(parts))
	for i, part := range parts {
		items[i] = Value{Type: BulkString, Str: part}
	}
	return Value{Type: Array, Array: items}, nil
}
