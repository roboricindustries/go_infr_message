package envelope_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/roboricindustries/go_infr_message/envelope"
	"github.com/roboricindustries/go_infr_message/messages"
	v1 "github.com/roboricindustries/go_infr_message/src/v1/messages"
)

type item struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func ExampleDecodeBody() {
	data := []byte(`{"head":{"event_type":"stock.added"},"body":{"name":"pen","count":3}}`)
	body, err := envelope.DecodeBody[item](data, "stock.added")
	if err != nil {
		panic(err)
	}
	fmt.Println(body.Name, body.Count)
	// Output: pen 3
}

func TestMessageFormats(t *testing.T) {
	want := item{"pen", 3}
	for name, msg := range map[string]any{
		"RFC3339": messages.Message[item]{Head: messages.Head{Eventtype: "add", Time: time.Unix(123, 0).UTC()}, Body: want},
		"integer": v1.Message[item]{Head: v1.Head{Eventtype: "add", Time: 123}, Body: want},
	} {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(msg)
			if err != nil {
				t.Fatal(err)
			}
			got, err := envelope.DecodeBody[item](data, "add")
			if err != nil || got != want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestEventAndBodyErrors(t *testing.T) {
	for _, tc := range []struct {
		name, data, expected string
		want                 error
	}{
		{"blank expected", `{}`, " ", envelope.ErrMissingEvent},
		{"missing head", `{"body":{}}`, "add", envelope.ErrMissingEvent},
		{"blank event", `{"head":{"event_type":" "}}`, "add", envelope.ErrMissingEvent},
		{"case sensitive", `{"head":{"event_type":"ADD"},"body":42}`, "add", envelope.ErrUnexpectedEvent},
		{"missing body", `{"head":{"event_type":"add"}}`, "add", envelope.ErrMissingBody},
		{"null body", `{"head":{"event_type":"add"},"body": null }`, "add", envelope.ErrMissingBody},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := envelope.DecodeBody[item]([]byte(tc.data), tc.expected)
			if !errors.Is(err, tc.want) || got != (item{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestJSONErrors(t *testing.T) {
	_, err := envelope.DecodeBody[item]([]byte(`{}{}`), "add")
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("expected syntax error, got %v", err)
	}
	got, err := envelope.DecodeBody[item]([]byte(`{"head":{"event_type":"add"},"body":{"name":"pen","count":"bad"}}`), "add")
	var mismatch *json.UnmarshalTypeError
	if !errors.As(err, &mismatch) || got != (item{}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestZeroBody(t *testing.T) {
	got, err := envelope.DecodeBody[int]([]byte(`{"head":{"event_type":"count"},"body":0}`), "count")
	if err != nil || got != 0 {
		t.Fatalf("got %d, %v", got, err)
	}
}
