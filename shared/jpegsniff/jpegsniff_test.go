package jpegsniff

import "testing"

func TestLooksLikeJPEG(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
		want    bool
	}{
		{name: "nil", payload: nil, want: false},
		{name: "empty", payload: []byte{}, want: false},
		{name: "too short to hold both markers", payload: []byte{0xFF, 0xD8, 0xFF}, want: false},
		{name: "shortest accepted payload", payload: []byte{0xFF, 0xD8, 0xFF, 0xD9}, want: true},
		{name: "markers with body between", payload: []byte{0xFF, 0xD8, 0xAA, 0xBB, 0xFF, 0xD9}, want: true},
		{name: "wrong start marker", payload: []byte{0x00, 0xD8, 0xAA, 0xFF, 0xD9}, want: false},
		{name: "wrong end marker", payload: []byte{0xFF, 0xD8, 0xAA, 0xFF, 0x00}, want: false},
		{name: "truncated frame keeping its tail still passes", payload: []byte{0xFF, 0xD8, 0xFF, 0xD9}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LooksLikeJPEG(tt.payload); got != tt.want {
				t.Errorf("LooksLikeJPEG(%#v) = %v, want %v", tt.payload, got, tt.want)
			}
		})
	}
}
