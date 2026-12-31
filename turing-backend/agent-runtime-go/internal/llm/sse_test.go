package llm

import (
	"strings"
	"testing"
)

func TestSSEScannerHandlesBOMCRLFCommentsMultilineAndEOFFlush(t *testing.T) {
	input := "\uFEFF: keepalive comment\r\n" +
		"event: message_start\r\n" +
		"data: {\"a\":1}\r\n" +
		"\r\n" +
		"event: multi\r" +
		"data: line1\r" +
		"data: line2\r" +
		"\r" +
		"event: eof_event\n" +
		"data: trailing_without_blank_line"

	scanner := newSSEScanner(strings.NewReader(input))
	var events []sseEvent
	for {
		ev, ok, err := scanner.Next()
		if err != nil {
			t.Fatalf("unexpected scanner error: %v", err)
		}
		if !ok {
			break
		}
		events = append(events, ev)
	}
	if len(events) != 3 {
		t.Fatalf("events = %+v, want 3", events)
	}
	if events[0].Event != "message_start" || events[0].Data != `{"a":1}` {
		t.Fatalf("event[0] = %+v", events[0])
	}
	if events[1].Event != "multi" || events[1].Data != "line1\nline2" {
		t.Fatalf("event[1] = %+v", events[1])
	}
	if events[2].Event != "eof_event" || events[2].Data != "trailing_without_blank_line" {
		t.Fatalf("event[2] = %+v", events[2])
	}
}

func TestSSEScannerRejectsOversizedLineAndDataPayload(t *testing.T) {
	t.Run("oversized physical line", func(t *testing.T) {
		scanner := newSSEScanner(strings.NewReader("data: " + strings.Repeat("x", maxStreamTokenBytes+1) + "\n\n"))
		_, _, err := scanner.Next()
		if !isSSEBadChunkError(err) {
			t.Fatalf("err = %v, want bad chunk error", err)
		}
	})

	t.Run("oversized multiline data", func(t *testing.T) {
		half := strings.Repeat("a", maxSSEEventDataBytes/2+16)
		scanner := newSSEScanner(strings.NewReader("data: " + half + "\ndata: " + half + "\n\n"))
		_, _, err := scanner.Next()
		if !isSSEBadChunkError(err) {
			t.Fatalf("err = %v, want bad chunk error", err)
		}
	})
}
