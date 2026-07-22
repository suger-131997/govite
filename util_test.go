package govite_test

import (
	"errors"
	"testing"

	"github.com/suger-131997/govite"
)

func TestOptional(t *testing.T) {
	t.Run("string", func(t *testing.T) {
		tests := []struct {
			name      string
			optional  govite.Optional[string]
			wantValue string
			wantValid bool
		}{
			{"zero value", govite.Optional[string]{}, "", false},
			{"some with value", govite.Some("hello"), "hello", true},
			{"some with empty string", govite.Some(""), "", true},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				v, ok := tt.optional.Get()
				if ok != tt.wantValid {
					t.Fatalf("valid: got %v, want %v", ok, tt.wantValid)
				}
				if v != tt.wantValue {
					t.Fatalf("value: got %q, want %q", v, tt.wantValue)
				}
			})
		}
	})
}

func TestTry(t *testing.T) {
	sentinelErr := errors.New("sentinel")

	tests := []struct {
		name    string
		f       func()
		wantErr string
		checkIs error
	}{
		{"no panic", func() {}, "", nil},
		{"panic with error", func() { panic(sentinelErr) }, "sentinel", sentinelErr},
		{"panic with string", func() { panic("something went wrong") }, "something went wrong", nil},
		{"panic with int", func() { panic(123) }, "123", nil},
		{"panic with nil", func() { panic(nil) }, "runtime error: panic called with nil argument", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := govite.Try(tt.f)

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error %q, got nil", tt.wantErr)
			}
			if err.Error() != tt.wantErr {
				t.Fatalf("error message: got %q, want %q", err.Error(), tt.wantErr)
			}
			if tt.checkIs != nil && !errors.Is(err, tt.checkIs) {
				t.Fatalf("errors.Is: got %v, want %v", err, tt.checkIs)
			}
		})
	}
}
