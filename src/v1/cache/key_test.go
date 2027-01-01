package cache_test

import (
	"testing"

	"github.com/roboricindustries/go_infr_message/src/v1/cache"
)

func TestGenerateKey(t *testing.T) {
	for _, tc := range []struct {
		name   string
		fields map[string]any
		want   string
	}{
		{"nil", nil, "demo:"},
		{"empty", map[string]any{}, "demo:"},
		{"sorted", map[string]any{"zone": "east", "id": 7}, "demo:id:7@zone:east"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := cache.GenerateKey("demo:", tc.fields); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
