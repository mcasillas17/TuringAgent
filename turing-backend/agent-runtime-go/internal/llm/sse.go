package llm

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

const maxSSEEventDataBytes = maxStreamTokenBytes

var errSSELineTooLong = errors.New("SSE line exceeds maximum size")

type sseEvent struct {
	Event string
	Data  string
}

type sseScanner struct {
	scanner   *bufio.Scanner
	firstLine bool
}

func newSSEScanner(r io.Reader) *sseScanner {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxStreamTokenBytes)
	scanner.Split(splitSSELines)
	return &sseScanner{scanner: scanner, firstLine: true}
}

// Next reads the next complete SSE event with non-empty data lines.
// Returns (event, true, nil) for an event, (zero, false, nil) on clean EOF,
// or (zero, false, err) on read error or oversized event/line.
func (s *sseScanner) Next() (sseEvent, bool, error) {
	var eventName string
	var dataLines []string
	dataBytes := 0
	for s.scanner.Scan() {
		line := s.scanner.Text()
		if s.firstLine {
			line = strings.TrimPrefix(line, "\uFEFF")
			s.firstLine = false
		}
		if line == "" {
			if len(dataLines) > 0 {
				return sseEvent{
					Event: eventName,
					Data:  strings.Join(dataLines, "\n"),
				}, true, nil
			}
			eventName = ""
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		field, value, found := strings.Cut(line, ":")
		if !found {
			value = ""
		}
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			if len(value) > maxSSEEventDataBytes {
				return sseEvent{}, false, fmt.Errorf("SSE event name exceeds %d bytes", maxSSEEventDataBytes)
			}
			eventName = value
		case "data":
			additionalBytes := len(value)
			if len(dataLines) > 0 {
				additionalBytes++
			}
			if additionalBytes > maxSSEEventDataBytes-dataBytes {
				return sseEvent{}, false, errSSEDataTooLong
			}
			dataLines = append(dataLines, value)
			dataBytes += additionalBytes
		}
	}
	if err := s.scanner.Err(); err != nil {
		return sseEvent{}, false, err
	}
	// A final event terminated by EOF without a trailing blank line is still
	// delivered so providers that close immediately after the last data line
	// are not treated as truncated.
	if len(dataLines) > 0 {
		return sseEvent{
			Event: eventName,
			Data:  strings.Join(dataLines, "\n"),
		}, true, nil
	}
	return sseEvent{}, false, nil
}

var errSSEDataTooLong = fmt.Errorf("SSE event data exceeds %d bytes", maxSSEEventDataBytes)

func isSSEBadChunkError(err error) bool {
	return errors.Is(err, errSSELineTooLong) || errors.Is(err, errSSEDataTooLong)
}

func splitSSELines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	for i, b := range data {
		switch b {
		case '\n':
			return i + 1, data[:i], nil
		case '\r':
			if i+1 == len(data) && !atEOF {
				return 0, nil, nil
			}
			advance := i + 1
			if i+1 < len(data) && data[i+1] == '\n' {
				advance++
			}
			return advance, data[:i], nil
		}
	}
	if len(data) >= maxStreamTokenBytes {
		return 0, nil, errSSELineTooLong
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
