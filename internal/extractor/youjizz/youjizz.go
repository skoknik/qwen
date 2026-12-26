// Package youjizz — экстрактор YouJizz youjizz.com (1-to-1 аналог yt_dlp/extractor/youjizz.py).
package youjizz

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "youjizz" }

func (e *Extractor) Domains() []string {
	return []string{"youjizz.com", "www.youjizz.com", "m.youjizz.com"}
}

var (
	reYJID        = regexp.MustCompile(`(?:/videos/(?:embed/)?(?:[^/]*-)?(\d+)(?:\.html)?)`)
	reYJEncodings = regexp.MustCompile(`(?s)var\s+dataEncodings\s*=\s*(\[.*?\]);`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYJID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "youjizz"
	if m := reYJID.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	body, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("YouJizz: %w", err)
	}
	if m := reYJEncodings.FindStringSubmatch(body); m != nil {
		return ParseEncodingsJSON(m[1], id, u.String())
	}
	return ParseEncodingsJSON(body, id, u.String())
}

type yjEncoding struct {
	Quality  string `json:"quality"`
	Filename string `json:"filename"`
}

// ParseEncodingsJSON разбирает JSON-массив dataEncodings YouJizz.
func ParseEncodingsJSON(raw, id, pageURL string) (*model.VideoInfo, error) {
	var encs []yjEncoding
	if err := json.Unmarshal([]byte(raw), &encs); err != nil {
		return nil, fmt.Errorf("разбор JSON YouJizz: %w", err)
	}
	var formats []model.Format
	for i, enc := range encs {
		src := strings.TrimSpace(enc.Filename)
		if src == "" {
			continue
		}
		if strings.HasPrefix(src, "//") {
			src = "https:" + src
		}
		ext, proto := "mp4", "https"
		if strings.Contains(src, ".m3u8") {
			ext, proto = "m3u8", "m3u8_native"
		}
		formats = append(formats, model.Format{
			ID:       fmt.Sprintf("youjizz-%s", enc.Quality),
			URL:      src,
			Ext:      ext,
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*50,
		})
	}
	if len(formats) == 0 {
		return nil, fmt.Errorf("потоки YouJizz %s не найдены", id)
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      "YouJizz " + id,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "youjizz",
		Formats:    formats,
	}, nil
}
