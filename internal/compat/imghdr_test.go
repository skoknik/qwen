package compat

import "testing"

func TestWhatImage(t *testing.T) {
	if got := WhatImage([]byte{0xFF, 0xD8, 0xFF, 0xE0}); got != "jpeg" {
		t.Fatalf("jpeg = %q", got)
	}
	if got := WhatImage([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}); got != "png" {
		t.Fatalf("png = %q", got)
	}
	if got := WhatImage([]byte("RIFF\x00\x00\x00\x00WEBP")); got != "webp" {
		t.Fatalf("webp = %q", got)
	}
	if got := WhatImage([]byte("GIF89a")); got != "gif" {
		t.Fatalf("gif = %q", got)
	}
}
