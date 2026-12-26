// Package compat — 1-to-1 аналог yt_dlp/compat/imghdr.py:
// определение типа изображения по сигнатурным байтам (magic bytes).
package compat

import "bytes"

// WhatImage определяет формат изображения по первым байтам (jpeg, png, gif, webp, avif, bmp).
func WhatImage(header []byte) string {
	switch {
	case len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF:
		return "jpeg"
	case len(header) >= 8 && bytes.Equal(header[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}):
		return "png"
	case len(header) >= 6 && (bytes.HasPrefix(header, []byte("GIF87a")) || bytes.HasPrefix(header, []byte("GIF89a"))):
		return "gif"
	case len(header) >= 12 && bytes.Equal(header[:4], []byte("RIFF")) && bytes.Equal(header[8:12], []byte("WEBP")):
		return "webp"
	case len(header) >= 12 && bytes.Equal(header[4:8], []byte("ftyp")) && (bytes.Contains(header[8:12], []byte("avif")) || bytes.Contains(header[8:12], []byte("avis"))):
		return "avif"
	case len(header) >= 2 && header[0] == 'B' && header[1] == 'M':
		return "bmp"
	default:
		return ""
	}
}
