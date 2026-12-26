package aes

import (
	"bytes"
	"testing"
)

func TestCBCRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	iv := SequenceIV(42)
	plain := []byte("HLS encrypted segment payload")

	enc, err := EncryptCBC(plain, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecryptCBC(enc, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, plain) {
		t.Fatalf("got %q, want %q", dec, plain)
	}
}

func TestCTRRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	iv := SequenceIV(7)
	plain := []byte("stream data 123")

	enc, err := DecryptCTR(plain, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := DecryptCTR(enc, key, iv)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, plain) {
		t.Fatalf("CTR mismatch: %q", dec)
	}
}
