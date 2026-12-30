package paste

import (
	"errors"
	"unicode/utf16"
)

const maxUnits = 20

var ErrFocusChanged = errors.New("focus changed; use Command+V to paste the saved transcript")

func guardedChunks(text string, allowed func() bool, emit func([]uint16) error) error {
	units := utf16.Encode([]rune(text))
	for len(units) > 0 {
		if allowed == nil || !allowed() {
			return ErrFocusChanged
		}
		n := min(len(units), maxUnits)
		if n < len(units) && units[n-1] >= 0xD800 && units[n-1] <= 0xDBFF {
			n--
		}
		if err := emit(units[:n]); err != nil {
			return err
		}
		units = units[n:]
	}
	return nil
}
