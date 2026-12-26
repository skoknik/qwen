// Package substack — экстрактор Substack Podcasts & Video substack.com (1-to-1 аналог yt_dlp/extractor/substack.py).
package substack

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

func (e *Extractor) Name() string { return "substack" }

func (e *Extractor) Domains() []string {
	return []string{"substack.com", "www.substack.com"}
}

var reSubstackPost = regexp.MustCompile(`/p/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reSubstackPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reSubstackPost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Substack из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Substack page: %w", err)
	}
	return ParsePreloadsHTML(htmlDoc, slug, u.String())
}

var reSubstackPreloads = regexp.MustCompile(`window\._preloads\s*=\s*JSON\.parse\("((?:\\.|[^"\\])*)"\)`)

type substackPreloads struct {
	Post struct {
		ID              json.Number `json:"id"`
		Title           string      `json:"title"`
		Subtitle        string      `json:"subtitle"`
		CoverImage      string      `json:"cover_image"`
		PodcastURL      string      `json:"podcast_url"`
		PodcastDuration float64     `json:"podcast_duration"`
		VideoUpload     struct {
			ID          string  `json:"id"`
			MuxPlayback string  `json:"mux_playback_id"`
			Duration    float64 `json:"duration"`
		} `json:"videoUpload"`
	} `json:"post"`
	Pub struct {
		Name string `json:"name"`
	} `json:"pub"`
}

// ParsePreloadsHTML извлекает видео Mux и аудиоподкаст из window._preloads Substack.
func ParsePreloadsHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reSubstackPreloads.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("window._preloads Substack %s не найден", fallbackID)
	}
	var unescaped string
	if err := json.Unmarshal([]byte(`"`+m[1]+`"`), &unescaped); err != nil {
		return nil, fmt.Errorf("декодирование строки Substack: %w", err)
	}
	return ParsePreloadsJSON([]byte(unescaped), fallbackID, pageURL)
}

// ParsePreloadsJSON разбирает JSON объекта _preloads Substack.
func ParsePreloadsJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var pl substackPreloads
	if err := json.Unmarshal(data, &pl); err != nil {
		return nil, fmt.Errorf("разбор JSON Substack: %w", err)
	}
	p := pl.Post
	id := p.ID.String()
	if id == "" {
		id = fallbackID
	}
	dur := p.VideoUpload.Duration
	if dur == 0 {
		dur = p.PodcastDuration
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       p.Title,
		Description: p.Subtitle,
		Uploader:    pl.Pub.Name,
		Duration:    dur,
		Thumbnail:   p.CoverImage,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "substack",
	}
	if p.VideoUpload.MuxPlayback != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "mux-hls",
			URL:      "https://stream.mux.com/" + p.VideoUpload.MuxPlayback + ".m3u8",
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if p.PodcastURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "podcast",
			URL:      p.PodcastURL,
			Ext:      "mp3",
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("медиапотоки Substack %s не найдены", id)
	}
	return info, nil
}
