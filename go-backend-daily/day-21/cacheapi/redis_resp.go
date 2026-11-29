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

// RedisClient is a deliberately small RESP2 teaching client. It opens one TCP
// connection per command so the example stays dependency-free and easy to
// inspect. For production, prefer go-redis with pooling, TLS, Sentinel/Cluster,
// metrics and carefully configured retries.
type RedisClient struct {
	Addr        string
	Username    string
	Password    string
	DB          int
	Timeout     time.Duration
	DialTimeout time.Duration
}

func NewRedisClient(addr, password string) *RedisClient {
	return &RedisClient{Addr: addr, Password: password, Timeout: 2 * time.Second, DialTimeout: 2 * time.Second}
}

func (c *RedisClient) Ping(ctx context.Context) error {
	value, err := c.command(ctx, "PING")
	if err != nil {
		return err
	}
	if value != "PONG" {
		return fmt.Errorf("unexpected Redis PING response: %v", value)
	}
	return nil
}

func (c *RedisClient) Get(ctx context.Context, key string) (string, error) {
	value, err := c.command(ctx, "GET", key)
	if err != nil {
		return "", err
	}
	if value == nil {
		return "", ErrCacheMiss
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected Redis GET response type %T", value)
	}
	return text, nil
}

func (c *RedisClient) Set(ctx context.Context, key, value string, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("Redis SET TTL must be positive")
	}
	ttlMS := ttl.Milliseconds()
	if ttlMS < 1 {
		ttlMS = 1
	}
	response, err := c.command(ctx, "SET", key, value, "PX", strconv.FormatInt(ttlMS, 10))
	if err != nil {
		return err
	}
	if response != "OK" {
		return fmt.Errorf("unexpected Redis SET response: %v", response)
	}
	return nil
}

func (c *RedisClient) Delete(ctx context.Context, key string) error {
	_, err := c.command(ctx, "DEL", key)
	return err
}

const incrementWindowScript = `
local current = redis.call('INCR', KEYS[1])
if current == 1 or redis.call('PTTL', KEYS[1]) < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
return current
`

func (c *RedisClient) IncrementWindow(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	if ttl <= 0 {
		return 0, errors.New("Redis rate-limit TTL must be positive")
	}
	value, err := c.command(ctx, "EVAL", incrementWindowScript, "1", key, strconv.FormatInt(ttl.Milliseconds(), 10))
	if err != nil {
		return 0, err
	}
	count, ok := value.(int64)
	if !ok {
		return 0, fmt.Errorf("unexpected Redis EVAL response type %T", value)
	}
	return count, nil
}

func (c *RedisClient) command(ctx context.Context, args ...string) (any, error) {
	if c.Addr == "" {
		return nil, errors.New("Redis address is required")
	}
	dialTimeout := c.DialTimeout
	if dialTimeout <= 0 {
		dialTimeout = 2 * time.Second
	}
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", c.Addr)
	if err != nil {
		return nil, fmt.Errorf("connect to Redis: %w", err)
	}
	defer conn.Close()
	stopCancel := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopCancel()

	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	deadline := time.Now().Add(timeout)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	if c.Password != "" {
		var authArgs []string
		if c.Username != "" {
			authArgs = []string{"AUTH", c.Username, c.Password}
		} else {
			authArgs = []string{"AUTH", c.Password}
		}
		if err := writeCommand(writer, authArgs...); err != nil {
			return nil, err
		}
		if _, err := readRESP(reader); err != nil {
			return nil, fmt.Errorf("Redis AUTH: %w", err)
		}
	}
	if c.DB != 0 {
		if err := writeCommand(writer, "SELECT", strconv.Itoa(c.DB)); err != nil {
			return nil, err
		}
		if _, err := readRESP(reader); err != nil {
			return nil, fmt.Errorf("Redis SELECT: %w", err)
		}
	}
	if err := writeCommand(writer, args...); err != nil {
		return nil, err
	}
	return readRESP(reader)
}

func writeCommand(w *bufio.Writer, args ...string) error {
	if len(args) == 0 {
		return errors.New("Redis command cannot be empty")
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
		value, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP integer %q: %w", line, err)
		}
		return value, nil
	case '$':
		length, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP bulk length %q: %w", line, err)
		}
		if length == -1 {
			return nil, nil
		}
		if length < -1 {
			return nil, errors.New("invalid negative RESP bulk length")
		}
		payload := make([]byte, length+2)
		if _, err := io.ReadFull(r, payload); err != nil {
			return nil, err
		}
		if string(payload[length:]) != "\r\n" {
			return nil, errors.New("invalid RESP bulk terminator")
		}
		return string(payload[:length]), nil
	case '*':
		count, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid RESP array length %q: %w", line, err)
		}
		if count == -1 {
			return nil, nil
		}
		if count < -1 {
			return nil, errors.New("invalid negative RESP array length")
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
		return nil, fmt.Errorf("unsupported RESP prefix %q", prefix)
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
