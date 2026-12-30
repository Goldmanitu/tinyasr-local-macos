package hotkey

import "testing"

func TestLocalChords(t *testing.T) {
	for _, tc := range []struct {
		c  []uint16
		p  map[uint16]bool
		ok bool
	}{
		{[]uint16{55, 58}, map[uint16]bool{55: true, 58: true}, true},
		{[]uint16{55, 58, 18}, map[uint16]bool{55: true, 58: true, 18: true}, true},
		{[]uint16{55, 58}, map[uint16]bool{54: true, 61: true}, false},
		{[]uint16{55, 58}, map[uint16]bool{55: true, 58: true, 56: true}, false},
		{[]uint16{55, 58}, map[uint16]bool{55: true, 58: false}, false},
		{[]uint16{0, 1}, map[uint16]bool{0: true, 1: true}, false},
		{[]uint16{55, 55}, map[uint16]bool{55: true}, false},
	} {
		if got := exactChord(tc.c, tc.p); got != tc.ok {
			t.Errorf("%v: got %v want %v", tc.c, got, tc.ok)
		}
	}
}
