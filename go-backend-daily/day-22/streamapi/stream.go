package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Job struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

type StreamEntry struct {
	ID     string
	Fields map[string]string
}

type StreamStore interface {
	Ping(context.Context) error
	Enqueue(context.Context, Job) (string, error)
	EnsureGroup(context.Context) error
	ReadGroup(context.Context, string, int64, time.Duration) ([]StreamEntry, error)
	AutoClaim(context.Context, string, time.Duration, string, int64) (string, []StreamEntry, error)
	PendingDeliveries(context.Context, string) (int64, error)
	Ack(context.Context, string) error
	DeadLetter(context.Context, StreamEntry, string, int64) error
}

type RedisStreamStore struct {
	Client *RedisClient
	Stream string
	Group  string
	DLQ    string
}

func NewRedisStreamStore(client *RedisClient, stream, group, dlq string) *RedisStreamStore {
	return &RedisStreamStore{Client: client, Stream: stream, Group: group, DLQ: dlq}
}

func (s *RedisStreamStore) Ping(ctx context.Context) error {
	value, err := s.Client.Do(ctx, "PING")
	if err != nil {
		return err
	}
	if value != "PONG" {
		return fmt.Errorf("unexpected PING response: %v", value)
	}
	return nil
}

func (s *RedisStreamStore) Enqueue(ctx context.Context, job Job) (string, error) {
	value, err := s.Client.Do(ctx,
		"XADD", s.Stream, "*",
		"job_id", job.ID,
		"type", job.Type,
		"payload", job.Payload,
	)
	if err != nil {
		return "", err
	}
	id, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("unexpected XADD response %T", value)
	}
	return id, nil
}

func (s *RedisStreamStore) EnsureGroup(ctx context.Context) error {
	_, err := s.Client.Do(ctx, "XGROUP", "CREATE", s.Stream, s.Group, "0", "MKSTREAM")
	if err != nil && strings.Contains(strings.ToUpper(err.Error()), "BUSYGROUP") {
		return nil
	}
	return err
}

func (s *RedisStreamStore) ReadGroup(ctx context.Context, consumer string, count int64, block time.Duration) ([]StreamEntry, error) {
	blockMS := block.Milliseconds()
	if blockMS < 1 {
		blockMS = 1
	}
	value, err := s.Client.Do(ctx,
		"XREADGROUP", "GROUP", s.Group, consumer,
		"COUNT", strconv.FormatInt(count, 10),
		"BLOCK", strconv.FormatInt(blockMS, 10),
		"STREAMS", s.Stream, ">",
	)
	if err != nil {
		return nil, err
	}
	if value == nil {
		return nil, nil
	}
	return parseReadGroupResponse(value)
}

func (s *RedisStreamStore) AutoClaim(ctx context.Context, consumer string, minIdle time.Duration, cursor string, count int64) (string, []StreamEntry, error) {
	idleMS := minIdle.Milliseconds()
	if idleMS < 0 {
		idleMS = 0
	}
	value, err := s.Client.Do(ctx,
		"XAUTOCLAIM", s.Stream, s.Group, consumer,
		strconv.FormatInt(idleMS, 10), cursor,
		"COUNT", strconv.FormatInt(count, 10),
	)
	if err != nil {
		return "", nil, err
	}
	parts, ok := value.([]any)
	if !ok || len(parts) < 2 {
		return "", nil, fmt.Errorf("unexpected XAUTOCLAIM response %T", value)
	}
	next, err := valueString(parts[0])
	if err != nil {
		return "", nil, err
	}
	entries, err := parseEntries(parts[1])
	return next, entries, err
}

func (s *RedisStreamStore) PendingDeliveries(ctx context.Context, id string) (int64, error) {
	value, err := s.Client.Do(ctx, "XPENDING", s.Stream, s.Group, id, id, "1")
	if err != nil {
		return 0, err
	}
	rows, ok := value.([]any)
	if !ok {
		return 0, fmt.Errorf("unexpected XPENDING response %T", value)
	}
	if len(rows) == 0 {
		return 0, errors.New("message is no longer pending")
	}
	row, ok := rows[0].([]any)
	if !ok || len(row) < 4 {
		return 0, errors.New("malformed XPENDING row")
	}
	return valueInt64(row[3])
}

func (s *RedisStreamStore) Ack(ctx context.Context, id string) error {
	_, err := s.Client.Do(ctx, "XACK", s.Stream, s.Group, id)
	return err
}

func (s *RedisStreamStore) DeadLetter(ctx context.Context, entry StreamEntry, reason string, attempts int64) error {
	_, err := s.Client.Do(ctx,
		"XADD", s.DLQ, "*",
		"source_stream", s.Stream,
		"source_id", entry.ID,
		"job_id", entry.Fields["job_id"],
		"type", entry.Fields["type"],
		"payload", entry.Fields["payload"],
		"error", reason,
		"attempts", strconv.FormatInt(attempts, 10),
	)
	return err
}

func parseReadGroupResponse(value any) ([]StreamEntry, error) {
	streams, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("unexpected XREADGROUP response %T", value)
	}
	var all []StreamEntry
	for _, streamValue := range streams {
		stream, ok := streamValue.([]any)
		if !ok || len(stream) != 2 {
			return nil, errors.New("malformed XREADGROUP stream block")
		}
		entries, err := parseEntries(stream[1])
		if err != nil {
			return nil, err
		}
		all = append(all, entries...)
	}
	return all, nil
}

func parseEntries(value any) ([]StreamEntry, error) {
	rows, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("expected stream entry array, got %T", value)
	}
	entries := make([]StreamEntry, 0, len(rows))
	for _, rowValue := range rows {
		row, ok := rowValue.([]any)
		if !ok || len(row) != 2 {
			return nil, errors.New("malformed stream entry")
		}
		id, err := valueString(row[0])
		if err != nil {
			return nil, err
		}
		pairs, ok := row[1].([]any)
		if !ok || len(pairs)%2 != 0 {
			return nil, errors.New("malformed stream field pairs")
		}
		fields := make(map[string]string, len(pairs)/2)
		for i := 0; i < len(pairs); i += 2 {
			key, err := valueString(pairs[i])
			if err != nil {
				return nil, err
			}
			value, err := valueString(pairs[i+1])
			if err != nil {
				return nil, err
			}
			fields[key] = value
		}
		entries = append(entries, StreamEntry{ID: id, Fields: fields})
	}
	return entries, nil
}

func valueString(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case int64:
		return strconv.FormatInt(v, 10), nil
	default:
		return "", fmt.Errorf("expected Redis string/integer, got %T", value)
	}
}

func valueInt64(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case string:
		return strconv.ParseInt(v, 10, 64)
	default:
		return 0, fmt.Errorf("expected Redis integer, got %T", value)
	}
}
