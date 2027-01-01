package envelope_test

import (
	"testing"

	"github.com/roboricindustries/go_infr_message/messages"
	v1 "github.com/roboricindustries/go_infr_message/src/v1/messages"
)

// Keep the opt-in checks in DecodeBody separate from the permissive readers.
func TestExistingReaders(t *testing.T) {
	for _, reader := range []struct {
		name    string
		event   func([]byte) (string, error)
		convert func([]byte, any) error
	}{
		{"messages", messages.GetEventType, messages.Convert},
		{"v1", v1.GetEventType, v1.Convert},
	} {
		t.Run(reader.name, func(t *testing.T) {
			for data, want := range map[string]string{
				`{}`: "",
				`{"head":{"event_type":"add"},"body":null}`: "add",
			} {
				if got, err := reader.event([]byte(data)); got != want || err != nil {
					t.Fatalf("event = %q, %v", got, err)
				}
			}
			if _, err := reader.event([]byte("{")); err == nil {
				t.Error("accepted incomplete JSON")
			}
			var got item
			if err := reader.convert([]byte(`{"count":2,"extra":true}`), &got); err != nil || got.Count != 2 {
				t.Fatalf("convert = %+v, %v", got, err)
			}
		})
	}
}
