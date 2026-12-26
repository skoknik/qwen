// Package appleconnect — экстрактор Apple Connect itunes.apple.com/post (1-to-1 аналог yt_dlp/extractor/appleconnect.py).
package appleconnect

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "appleconnect" }

func (e *Extractor) Domains() []string {
	return []string{"itunes.apple.com", "music.apple.com"}
}

var reAppleConnectPath = regexp.MustCompile(`/post/(idsa\.[a-f0-9-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reAppleConnectPath.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	id := "appleconnect"
	if m := reAppleConnectPath.FindStringSubmatch(u.Path); m != nil {
		id = m[1]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("AppleConnect: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reACJSON = regexp.MustCompile(`(?s)<script[^>]+id="shoebox-ember-data-store"[^>]*>(\{.*?\})</script>`)

type acPost struct {
	Title     string `json:"title"`
	Artist    string `json:"artistName"`
	Poster    string `json:"posterUrl"`
	StreamURL string `json:"streamUrl"`
}

// ParsePageHTML разбирает встроенные данные поста Apple Connect.
func ParsePageHTML(htmlDoc, id, pageURL string) (*model.VideoInfo, error) {
	m := reACJSON.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("пост AppleConnect %s не найден", id)
	}
	var p acPost
	if err := json.Unmarshal([]byte(m[1]), &p); err != nil {
		return nil, fmt.Errorf("разбор JSON AppleConnect: %w", err)
	}
	if p.StreamURL == "" {
		return nil, fmt.Errorf("поток AppleConnect %s не найден", id)
	}
	title := p.Title
	if title == "" {
		title = "Apple Connect " + id
	}
	return &model.VideoInfo{
		ID:         id,
		Title:      title,
		Uploader:   p.Artist,
		Thumbnail:  p.Poster,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "appleconnect",
		Formats: []model.Format{{
			ID:       "ac-stream",
			URL:      p.StreamURL,
			Ext:      "m4v",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
