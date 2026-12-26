// Сборщик storyboard-фрагментов в архив MHTML (1-to-1 аналог yt_dlp/downloader/mhtml.py).
package downloader

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// MHTMLPart представляет один кадр/фрагмент storyboard для упаковки в MHTML.
type MHTMLPart struct {
	URL         string
	ContentType string
	Data        []byte
}

// BuildMHTML упаковывает набор изображений/фрагментов в RFC 2557 multipart/related (.mhtml) файл.
func BuildMHTML(title string, parts []MHTMLPart) []byte {
	const boundary = "----=_godl_mhtml_boundary_001"
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buf, "Subject: %s\r\n", strings.ReplaceAll(title, "\n", " "))
	fmt.Fprintf(&buf, "Content-Type: multipart/related; boundary=\"%s\"\r\n\r\n", boundary)

	// Главный HTML-индекс со ссылками на все кадры.
	fmt.Fprintf(&buf, "--%s\r\n", boundary)
	fmt.Fprintf(&buf, "Content-Type: text/html; charset=utf-8\r\n\r\n")
	buf.WriteString("<!doctype html><html><body>\n")
	for i := range parts {
		fmt.Fprintf(&buf, "<img src=\"cid:part%d\" />\n", i)
	}
	buf.WriteString("</body></html>\r\n")

	for i, p := range parts {
		ct := p.ContentType
		if ct == "" {
			ct = "image/jpeg"
		}
		fmt.Fprintf(&buf, "--%s\r\n", boundary)
		fmt.Fprintf(&buf, "Content-Type: %s\r\n", ct)
		fmt.Fprintf(&buf, "Content-Transfer-Encoding: base64\r\n")
		fmt.Fprintf(&buf, "Content-ID: <part%d>\r\n", i)
		if p.URL != "" {
			fmt.Fprintf(&buf, "Content-Location: %s\r\n", p.URL)
		}
		buf.WriteString("\r\n")
		enc := base64.StdEncoding.EncodeToString(p.Data)
		for pos := 0; pos < len(enc); pos += 76 {
			end := pos + 76
			if end > len(enc) {
				end = len(enc)
			}
			buf.WriteString(enc[pos:end])
			buf.WriteString("\r\n")
		}
	}
	fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	return buf.Bytes()
}

// DownloadMHTML скачивает storyboard-изображения и сохраняет их в один .mhtml файл.
func (d *Downloader) DownloadMHTML(ctx context.Context, title string, urls []string, dest string, headers map[string]string) (int64, error) {
	if len(urls) == 0 {
		return 0, fmt.Errorf("mhtml: пустой список фрагментов")
	}
	parts := make([]MHTMLPart, 0, len(urls))
	for _, u := range urls {
		data, err := d.Client.GetContext(ctx, u, headers)
		if err != nil {
			return 0, err
		}
		parts = append(parts, MHTMLPart{URL: u, ContentType: "image/jpeg", Data: data})
	}
	out := BuildMHTML(title, parts)
	if dir := filepath.Dir(dest); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return 0, err
		}
	}
	if err := os.WriteFile(dest, out, 0o644); err != nil {
		return 0, err
	}
	return int64(len(out)), nil
}
