package paste

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestGuardedChunks(t *testing.T) {
	emitErr := errors.New("synthetic emitter failure")
	// An emoji crosses the nominal 20-unit boundary (19 BMP units before it).
	longText := strings.Repeat("а", 19) + "🙂" + strings.Repeat("русский текст 🚀 ", 6)
	tests := []struct {
		name             string
		text             string
		initiallyAllowed bool
		loseFocus        bool
		failEmit         bool
		wantError        bool
		wantEmitError    bool
		wantCalls        int // -1: successful multi-chunk output
	}{
		{"empty", "", true, false, false, false, false, 0},
		{"focus invalid initially", longText, false, false, false, true, false, 0},
		{"focus lost after first chunk", longText, true, true, false, true, false, 1},
		{"emitter failure", longText, true, false, true, true, true, 1},
		{"Cyrillic and surrogate pairs", longText, true, false, false, false, false, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allowed := tt.initiallyAllowed
			calls := 0
			var received []uint16
			err := guardedChunks(tt.text, func() bool { return allowed }, func(chunk []uint16) error {
				calls++
				if !allowed {
					t.Error("emission after focus became invalid")
				}
				if len(chunk) == 0 || len(chunk) > 20 {
					t.Fatalf("chunk length %d outside 1..20 UTF-16 units", len(chunk))
				}
				// Check each emitted chunk separately: Decode alone on the joined
				// output could conceal a surrogate pair split across events.
				for i := 0; i < len(chunk); i++ {
					switch {
					case chunk[i] >= 0xD800 && chunk[i] <= 0xDBFF:
						if i+1 == len(chunk) || chunk[i+1] < 0xDC00 || chunk[i+1] > 0xDFFF {
							t.Fatal("high surrogate without its low surrogate in the same chunk")
						}
						i++
					case chunk[i] >= 0xDC00 && chunk[i] <= 0xDFFF:
						t.Fatal("unpaired low surrogate")
					}
				}
				if tt.failEmit {
					return emitErr
				}
				received = append(received, chunk...)
				if tt.loseFocus {
					allowed = false
				}
				return nil
			})
			if (err != nil) != tt.wantError {
				t.Errorf("guardedChunks error %v, wantError=%v", err, tt.wantError)
			}
			if tt.wantEmitError && !errors.Is(err, emitErr) {
				t.Errorf("emitter error not preserved: %v", err)
			}
			if tt.wantCalls >= 0 && calls != tt.wantCalls {
				t.Errorf("emitter called %d times, want %d", calls, tt.wantCalls)
			} else if tt.wantCalls == -1 && calls < 2 {
				t.Errorf("long text emitted in %d chunks, want at least two", calls)
			}
			got := string(utf16.Decode(received))
			switch {
			case !tt.wantError && got != tt.text:
				t.Errorf("output %q, want %q", got, tt.text)
			case tt.loseFocus && (got == "" || got == tt.text || !strings.HasPrefix(tt.text, got)):
				t.Errorf("after focus loss expected only a nonempty proper prefix, got %q", got)
			case tt.wantError && !tt.loseFocus && got != "":
				t.Errorf("unexpected successful emission %q", got)
			}
		})
	}
}
