package stringutil

import "testing"

func TestEncodeURI(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "encodes spaces as percent20",
			input:    "a b",
			expected: "a%20b",
		},
		{
			name:     "preserves reserved uri characters",
			input:    ";/?:@&=+$,#",
			expected: ";/?:@&=+$,#",
		},
		{
			name:     "encodes brackets and unicode using utf8 bytes",
			input:    "①Ⅻㄨㄩ U1[abc]",
			expected: "%E2%91%A0%E2%85%AB%E3%84%A8%E3%84%A9%20U1%5Babc%5D",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := EncodeURI(tt.input); got != tt.expected {
				t.Fatalf("EncodeURI(%q) = %q, expected %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestJSStringRuneEncoding(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		runeValue    rune
		encodedBytes []byte
	}{
		{name: "bmp scalar", runeValue: 0xD7FF, encodedBytes: []byte("퟿")},
		{name: "high surrogate", runeValue: 0xD800, encodedBytes: []byte{0xED, 0xA0, 0x80}},
		{name: "low surrogate", runeValue: 0xDC00, encodedBytes: []byte{0xED, 0xB0, 0x80}},
		{name: "supplementary scalar", runeValue: '😀', encodedBytes: []byte("😀")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			encoded := EncodeJSStringRune(tt.runeValue)
			if got := []byte(encoded); string(got) != string(tt.encodedBytes) {
				t.Fatalf("EncodeJSStringRune(%#x) = % X, expected % X", tt.runeValue, got, tt.encodedBytes)
			}
			decoded, size := DecodeJSStringRune(encoded)
			if decoded != tt.runeValue || size != len(tt.encodedBytes) {
				t.Fatalf("DecodeJSStringRune(% X) = (%#x, %d), expected (%#x, %d)", tt.encodedBytes, decoded, size, tt.runeValue, len(tt.encodedBytes))
			}
		})
	}
}

func TestSurrogatePairConversion(t *testing.T) {
	t.Parallel()
	high, low := CodePointToSurrogatePair('😀')
	if high != 0xD83D || low != 0xDE00 {
		t.Fatalf("CodePointToSurrogatePair('😀') = (%#x, %#x), expected (0xD83D, 0xDE00)", high, low)
	}
	if got := SurrogatePairToCodePoint(high, low); got != '😀' {
		t.Fatalf("SurrogatePairToCodePoint(%#x, %#x) = %#x, expected %#x", high, low, got, '😀')
	}
}
