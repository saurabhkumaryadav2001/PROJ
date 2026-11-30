package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// RedisClient is a small RESP2 teaching client. It opens one TCP connection
// per command to keep the protocol visible. Use go-redis in production.
type RedisClient struct {
	Addr        string
	Username    string
	Password    string
	Timeout     time.Duration
	DialTimeout time.Duration
}

func NewRedisClient(addr, username, password string) *RedisClient {
	return &RedisClient{
		Addr: addr, Username: username, Password: password,
		Timeout: 5 * time.Second, DialTimeout: 2 * time.Second,
	}
}

// Do sends one Redis command and parses its RESP2 response.
func (c *RedisClient) Do(ctx context.Context, args ...string) (any, error) {
	if c.Addr == "" {
		return nil, errors.New("Redis address is required")
	}
	if len(args) == 0 {
		return nil, errors.New("Redis command cannot be empty")
	}

	dialTimeout := c.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 2 * time.Second
	}
	conn, err := (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}
	defer conn.Close()

	stopCancel := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopCancel()

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	deadline := time.Now().Add(timeout)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	if c.Password != "" {
		auth := []string{"AUTH", c.Password}
		if c.Username != "" {
			auth = []string{"AUTH", c.Username, c.Password}
		}
		if err := writeRESPCommand(writer, auth...); err != nil {
			return nil, err
		}
		if _, err := readRESP(reader); err != nil {
			return nil, fmt.Errorf("Redis AUTH: %w", err)
		}
	}

	if err := writeRESPCommand(writer, args...); err != nil {
		return nil, err
	}
	return readRESP(reader)
}

func writeRESPCommand(w *bufio.Writer, args ...string) error {
	if len(args) == 0 {
		return errors.New("empty Redis command")
	}
	if _, err := fmt.Fprintf(w, "*%d\r\n", len(args)); err != nil {
		return err
	}
	for _, arg := range args {
		if _, err := fmt.Fprintf(w, "$%d\r\n%s\r\n", len([]byte(arg)), arg); err != nil {
			return err
		}
	}
	return w.Flush()
}

func readRESP(r *bufio.Reader) (any, error) {
	prefix, err := r.ReadByte()
	if err != nil {
		return nil, err
	}
	line, err := readRESPLine(r)
	if err != nil {
		return nil, err
	}

	switch prefix {
	case '+':
		return line, nil
	case '-':
		return nil, redisServerError(line)
	case ':':
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP integer %q: %w", line, err)
		}
		return n, nil
	case '$':
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP bulk length %q: %w", line, err)
		}
		if n == -1 {
			return nil, nil
		}
		if n < -1 {
			return nil, errors.New("invalid negative RESP bulk length")
		}
		if n > 64*1024*1024 {
			return nil, errors.New("RESP bulk value exceeds 64 MiB teaching-client limit")
		}
		payload := make([]byte, n+2)
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
		if string(payload[n:]) != "\r\n" {
			return nil, errors.New("invalid RESP bulk terminator")
		}
		return string(payload[:n]), nil
	case '*':
		count, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP array length %q: %w", line, err)
		}
		if count == -1 {
			return nil, nil
		}
		if count < -1 || count > 1_000_000 {
			return nil, errors.New("invalid RESP array length")
		}
		items := make([]any, count)
		for i := range items {
			items[i], err = readRESP(r)
			if err != nil {
				return nil, err
			}
		}
		return items, nil
	default:
		return nil, fmt.Errorf("unsupported RESP2 prefix %q", prefix)
	}
}

func readRESPLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	if !strings.HasSuffix(line, "\r\n") {
		return "", errors.New("invalid RESP line terminator")
	}
	return strings.TrimSuffix(line, "\r\n"), nil
}

type redisServerError string

func (e redisServerError) Error() string { return string(e) }
