package mpf

import (
	"bytes"
	"testing"
)

func TestNibblesToByteValues(t *testing.T) {
	got := nibblesToByteValues([]Nibble{0x0a, 0x0b, 0x0c})
	want := []byte{0x0a, 0x0b, 0x0c}
	if !bytes.Equal(got, want) {
		t.Fatalf("nibblesToByteValues = %x, want %x", got, want)
	}
}

func TestNibblesToBytesEvenLength(t *testing.T) {
	got := nibblesToBytes([]Nibble{0x0a, 0x0b, 0x0c, 0x0d})
	want := []byte{0xab, 0xcd}
	if !bytes.Equal(got, want) {
		t.Fatalf("nibblesToBytes even length = %x, want %x", got, want)
	}
}
