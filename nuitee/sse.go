package nuitee

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	sseInitialBufSize = 64 * 1024
	sseMaxTokenSize   = 32 * 1024 * 1024 // Flight rates payloads can exceed 64KB on a single data line.
)

// StreamEvent represents a single Server-Sent Event parsed from a streaming endpoint.
type StreamEvent[T any] struct {
	Event       string
	ID          string
	Data        T
	RawData     []byte
	StreamError *APIError
}

// Stream reads typed Server-Sent Events from a streaming Nuitee API response.
type Stream[T any] struct {
	body    io.ReadCloser
	scanner *bufio.Scanner
	current StreamEvent[T]
	err     error
	closed  bool
}

func newStream[T any](resp *http.Response) *Stream[T] {
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, sseInitialBufSize), sseMaxTokenSize)
	return &Stream[T]{
		body:    resp.Body,
		scanner: scanner,
	}
}

// Next advances the stream to the next SSE event. It returns false when the
// stream finishes or encounters an error (check Err()).
func (s *Stream[T]) Next() bool {
	if s.closed || s.err != nil {
		return false
	}

	var (
		eventName string
		eventID   string
		dataLines [][]byte
		hasFields bool
	)

	dispatch := func() (bool, bool) {
		if !hasFields {
			return false, false
		}
		raw := bytes.Join(dataLines, []byte("\n"))
		ev := StreamEvent[T]{
			Event:   eventName,
			ID:      eventID,
			RawData: raw,
		}
		if ev.Event == "" {
			ev.Event = "message"
		}

		if len(bytes.TrimSpace(raw)) > 0 {
			if ev.Event == "error" {
				var errEnv struct {
					Error *ErrorDetail `json:"error"`
				}
				if err := json.Unmarshal(raw, &errEnv); err == nil && errEnv.Error != nil {
					ev.StreamError = &APIError{
						StatusCode: http.StatusOK,
						Detail:     errEnv.Error,
						RawBody:    string(raw),
					}
				} else {
					ev.StreamError = &APIError{
						StatusCode: http.StatusOK,
						RawBody:    string(raw),
					}
				}
			} else {
				var decoded T
				if err := json.Unmarshal(raw, &decoded); err != nil {
					s.err = fmt.Errorf("nuitee: decode SSE %q payload: %w", ev.Event, err)
					return false, true
				}
				ev.Data = decoded
			}
		}

		s.current = ev
		return true, false
	}

	for s.scanner.Scan() {
		line := s.scanner.Bytes()
		if len(line) == 0 {
			ok, failed := dispatch()
			if failed {
				return false
			}
			if ok {
				return true
			}
			eventName = ""
			eventID = ""
			dataLines = nil
			hasFields = false
			continue
		}

		if line[0] == ':' {
			continue
		}

		field, value, found := strings.Cut(string(line), ":")
		if found && strings.HasPrefix(value, " ") {
			value = value[1:]
		}

		switch field {
		case "event":
			eventName = value
			hasFields = true
		case "data":
			dataLines = append(dataLines, []byte(value))
			hasFields = true
		case "id":
			if !strings.ContainsRune(value, '\x00') {
				eventID = value
				hasFields = true
			}
		}
	}

	if err := s.scanner.Err(); err != nil {
		s.err = fmt.Errorf("nuitee: read SSE stream: %w", err)
		return false
	}

	ok, failed := dispatch()
	if failed {
		return false
	}
	return ok
}

// Event returns the most recently read SSE event.
func (s *Stream[T]) Event() StreamEvent[T] {
	return s.current
}

// Err returns the first non-EOF error encountered while reading or decoding the stream.
func (s *Stream[T]) Err() error {
	return s.err
}

// Close closes the underlying HTTP response body.
func (s *Stream[T]) Close() error {
	if s.closed {
		return nil
	}
	s.closed = true
	return s.body.Close()
}
