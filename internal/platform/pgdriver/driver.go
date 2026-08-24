// Package pgdriver is a small PostgreSQL wire driver for Chrona's SQL.
// It supports trusted database connections used by the Docker deployment.
package pgdriver

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

func init() { sql.Register("chrona-postgres", Driver{}) }

type Driver struct{}

func (Driver) Open(dsn string) (driver.Conn, error) { return open(dsn) }

type conn struct {
	net.Conn
	mu     sync.Mutex
	closed bool
}

func open(dsn string) (*conn, error) {
	u, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return nil, fmt.Errorf("postgres URL required")
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":5432"
	}
	network, err := net.DialTimeout("tcp", host, 5*time.Second)
	if err != nil {
		return nil, err
	}
	c := &conn{Conn: network}
	user := u.User.Username()
	if user == "" {
		user = "postgres"
	}
	db := strings.TrimPrefix(u.Path, "/")
	if db == "" {
		db = user
	}
	payload := appendInt32(nil, 196608)
	for _, pair := range [][2]string{{"user", user}, {"database", db}, {"client_encoding", "UTF8"}} {
		payload = append(payload, pair[0]...)
		payload = append(payload, 0)
		payload = append(payload, pair[1]...)
		payload = append(payload, 0)
	}
	payload = append(payload, 0)
	if err := c.writeStartup(payload); err != nil {
		_ = c.Close()
		return nil, err
	}
	if err := c.consumeStartup(); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (c *conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepared statements unsupported")
}
func (c *conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return nil
	}
	c.closed = true
	return c.Conn.Close()
}
func (c *conn) Begin() (driver.Tx, error) {
	if _, err := c.ExecContext(context.Background(), "BEGIN", nil); err != nil {
		return nil, err
	}
	return tx{c}, nil
}
func (c *conn) Ping(context.Context) error {
	_, err := c.ExecContext(context.Background(), "SELECT 1", nil)
	return err
}
func (c *conn) CheckNamedValue(*driver.NamedValue) error { return nil }
func (c *conn) BeginTx(ctx context.Context, _ driver.TxOptions) (driver.Tx, error) {
	if _, err := c.ExecContext(ctx, "BEGIN", nil); err != nil {
		return nil, err
	}
	return tx{c}, nil
}
func (c *conn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	_, tag, err := c.query(ctx, interpolate(q, args))
	if err != nil {
		return nil, err
	}
	return result{tag}, nil
}
func (c *conn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, _, err := c.query(ctx, interpolate(q, args))
	return rows, err
}

type tx struct{ c *conn }

func (t tx) Commit() error {
	_, err := t.c.ExecContext(context.Background(), "COMMIT", nil)
	return err
}
func (t tx) Rollback() error {
	_, err := t.c.ExecContext(context.Background(), "ROLLBACK", nil)
	return err
}

type result struct{ tag string }

func (r result) LastInsertId() (int64, error) { return 0, errors.New("unsupported") }
func (r result) RowsAffected() (int64, error) {
	fields := strings.Fields(r.tag)
	if len(fields) > 0 {
		n, _ := strconv.ParseInt(fields[len(fields)-1], 10, 64)
		return n, nil
	}
	return 0, nil
}

func (c *conn) query(ctx context.Context, query string) (*rows, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	if err := c.writeMessage('Q', append([]byte(query), 0)); err != nil {
		return nil, "", err
	}
	r := &rows{}
	for {
		typ, body, err := c.readMessage()
		if err != nil {
			return nil, "", err
		}
		switch typ {
		case 'T':
			r.columns, r.types = parseColumns(body)
		case 'D':
			r.values = append(r.values, parseRow(body, r.types))
		case 'C':
			r.tag = strings.TrimRight(string(body), "\x00")
		case 'E':
			return nil, "", parseError(body)
		case 'Z':
			return r, r.tag, nil
		}
	}
}
func (c *conn) writeStartup(payload []byte) error {
	buf := appendInt32(nil, int32(len(payload)+4))
	buf = append(buf, payload...)
	_, err := c.Write(buf)
	return err
}
func (c *conn) writeMessage(typ byte, payload []byte) error {
	buf := []byte{typ}
	buf = appendInt32(buf, int32(len(payload)+4))
	buf = append(buf, payload...)
	_, err := c.Write(buf)
	return err
}
func (c *conn) readMessage() (byte, []byte, error) {
	head := make([]byte, 5)
	if _, err := io.ReadFull(c, head); err != nil {
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint32(head[1:]))
	if n < 4 {
		return 0, nil, errors.New("invalid postgres packet")
	}
	body := make([]byte, n-4)
	_, err := io.ReadFull(c, body)
	return head[0], body, err
}
func (c *conn) consumeStartup() error {
	for {
		typ, body, err := c.readMessage()
		if err != nil {
			return err
		}
		switch typ {
		case 'R':
			if len(body) < 4 {
				return errors.New("invalid authentication response")
			}
			if binary.BigEndian.Uint32(body[:4]) != 0 {
				return errors.New("unsupported PostgreSQL authentication; use Docker trusted internal connection")
			}
		case 'E':
			return parseError(body)
		case 'Z':
			return nil
		}
	}
}
func appendInt32(dst []byte, n int32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(n))
	return append(dst, b[:]...)
}
func parseColumns(body []byte) ([]string, []uint32) {
	if len(body) < 2 {
		return nil, nil
	}
	n := int(binary.BigEndian.Uint16(body))
	pos := 2
	out := make([]string, 0, n)
	types := make([]uint32, 0, n)
	for i := 0; i < n; i++ {
		start := pos
		for pos < len(body) && body[pos] != 0 {
			pos++
		}
		out = append(out, string(body[start:pos]))
		pos++
		if pos+18 > len(body) {
			return out, types
		}
		pos += 6 // table OID and column attribute number
		types = append(types, binary.BigEndian.Uint32(body[pos:pos+4]))
		pos += 12 // type OID, size, modifier, format code
	}
	return out, types
}
func parseRow(body []byte, types []uint32) []driver.Value {
	if len(body) < 2 {
		return nil
	}
	n := int(binary.BigEndian.Uint16(body))
	pos := 2
	out := make([]driver.Value, 0, n)
	for i := 0; i < n; i++ {
		if pos+4 > len(body) {
			return out
		}
		length := int(int32(binary.BigEndian.Uint32(body[pos:])))
		pos += 4
		if length < 0 {
			out = append(out, nil)
			continue
		}
		if pos+length > len(body) {
			return out
		}
		raw := append([]byte(nil), body[pos:pos+length]...)
		if i < len(types) && (types[i] == 1114 || types[i] == 1184) {
			if parsed, err := parseTimestamp(string(raw)); err == nil {
				out = append(out, parsed)
			} else {
				out = append(out, raw)
			}
		} else {
			out = append(out, raw)
		}
		pos += length
	}
	return out
}
func parseError(body []byte) error {
	var pieces []string
	for p := 0; p < len(body) && body[p] != 0; {
		p++
		start := p
		for p < len(body) && body[p] != 0 {
			p++
		}
		if start < p {
			pieces = append(pieces, string(body[start:p]))
		}
		p++
	}
	return errors.New(strings.Join(pieces, ": "))
}

type rows struct {
	columns []string
	types   []uint32
	values  [][]driver.Value
	at      int
	tag     string
}

func (r *rows) Columns() []string { return r.columns }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.at >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.at])
	r.at++
	return nil
}
func interpolate(q string, args []driver.NamedValue) string {
	for i := len(args); i >= 1; i-- {
		q = strings.ReplaceAll(q, "$"+strconv.Itoa(i), quote(args[i-1].Value))
	}
	return q
}
func quote(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case bool:
		if x {
			return "TRUE"
		}
		return "FALSE"
	case time.Time:
		return "'" + x.UTC().Format(time.RFC3339Nano) + "'"
	case *time.Time:
		if x == nil {
			return "NULL"
		}
		return "'" + x.UTC().Format(time.RFC3339Nano) + "'"
	case []byte:
		return "'" + escape(string(x)) + "'"
	case string:
		return "'" + escape(x) + "'"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	default:
		return "'" + escape(fmt.Sprint(x)) + "'"
	}
}
func escape(s string) string { return strings.ReplaceAll(s, "'", "''") }
func parseTimestamp(raw string) (time.Time, error) {
	formats := []string{time.RFC3339Nano, "2006-01-02 15:04:05.999999-07", "2006-01-02 15:04:05-07", "2006-01-02 15:04:05.999999+00", "2006-01-02 15:04:05+00"}
	for _, format := range formats {
		if value, err := time.Parse(format, raw); err == nil {
			return value.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("parse PostgreSQL timestamp %q", raw)
}

var _ driver.Driver = Driver{}
var _ driver.Pinger = (*conn)(nil)
var _ driver.ExecerContext = (*conn)(nil)
var _ driver.QueryerContext = (*conn)(nil)
