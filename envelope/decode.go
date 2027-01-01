// Package envelope decodes event-specific bodies shared by both message formats.
package envelope

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrMissingEvent indicates a blank expected or received event type.
	ErrMissingEvent = errors.New("envelope: event type required")
	// ErrUnexpectedEvent indicates that the message belongs to a different handler.
	ErrUnexpectedEvent = errors.New("envelope: unexpected event type")
	// ErrMissingBody indicates an absent or null body.
	ErrMissingBody = errors.New("envelope: body required")
)

// DecodeBody checks head.event_type before decoding a non-null body into T.
// Event values must match exactly. Other header fields, including time, are
// ignored. Normal encoding/json field matching and unknown-field rules apply.
// Callers are responsible for validating fields within the decoded body.
// On failure DecodeBody returns the zero value of T.
func DecodeBody[T any](data []byte, expected string) (T, error) {
	var zero T
	if strings.TrimSpace(expected) == "" {
		return zero, ErrMissingEvent
	}
	var msg struct {
		Head struct {
			Event string `json:"event_type"`
		} `json:"head"`
		Body json.RawMessage `json:"body"`
	}
	if err := json.Unmarshal(data, &msg); err != nil {
		return zero, fmt.Errorf("envelope: decode message: %w", err)
	}
	if strings.TrimSpace(msg.Head.Event) == "" {
		return zero, ErrMissingEvent
	}
	if msg.Head.Event != expected {
		return zero, ErrUnexpectedEvent
	}
	if len(msg.Body) == 0 || bytes.Equal(msg.Body, []byte("null")) {
		return zero, ErrMissingBody
	}
	var body T
	if err := json.Unmarshal(msg.Body, &body); err != nil {
		return zero, fmt.Errorf("envelope: decode body: %w", err)
	}
	return body, nil
}
