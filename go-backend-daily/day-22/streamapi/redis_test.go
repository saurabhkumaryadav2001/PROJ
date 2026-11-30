package main

import (
	"bufio"
	"fmt"
	"strings"
	"testing"
)

func TestRESPParserNestedStreamResponse(t *testing.T) {
	input := "*1\r\n" +
		"*2\r\n$15\r\ngo-backend:jobs\r\n" +
		"*1\r\n*2\r\n$15\r\n1710000000000-0\r\n" +
		"*6\r\n$6\r\njob_id\r\n$5\r\njob-1\r\n" +
		"$4\r\ntype\r\n$5\r\nemail\r\n" +
		"$7\r\npayload\r\n$2\r\n{}\r\n"
	value, err := readRESP(bufio.NewReader(strings.NewReader(input)))
	if err != nil { t.Fatal(err) }
	entries, err := parseReadGroupResponse(value)
	if err != nil { t.Fatal(err) }
	if len(entries) != 1 { t.Fatalf("entries = %d, want 1", len(entries)) }
	if entries[0].ID != "1710000000000-0" || entries[0].Fields["job_id"] != "job-1" {
		t.Fatalf("unexpected entry: %#v", entries[0])
	}
}

func TestRESPParserBulkIntegerAndError(t *testing.T) {
	cases := []struct { name, input string; want any; wantErr bool }{
		{"simple", "+OK\r\n", "OK", false},
		{"integer", ":42\r\n", int64(42), false},
		{"bulk", "$5\r\nhello\r\n", "hello", false},
		{"null", "$-1\r\n", nil, false},
		{"error", "-ERR nope\r\n", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readRESP(bufio.NewReader(strings.NewReader(tc.input)))
			if (err != nil) != tc.wantErr { t.Fatalf("err=%v wantErr=%v", err, tc.wantErr) }
			if !tc.wantErr && fmt.Sprint(got) != fmt.Sprint(tc.want) { t.Fatalf("got %#v want %#v", got, tc.want) }
		})
	}
}
func TestParseEntriesRejectsOddFieldCount(t *testing.T) {
	_, err := parseEntries([]any{[]any{"1-0", []any{"job_id", "job-1", "type"}}})
	if err == nil { t.Fatal("expected malformed field-pair error") }
}
func TestParseEntriesRejectsWrongShape(t *testing.T) {
	_, err := parseEntries([]any{"not-an-entry"})
	if err == nil { t.Fatal("expected malformed entry error") }
}
