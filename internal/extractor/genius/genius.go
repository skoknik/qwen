// Package genius — экстрактор Genius Videos genius.com (1-to-1 аналог yt_dlp/extractor/genius.py).
package genius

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

func (e *Extractor) Name() string { return "genius" }

func (e *Extractor) Domains() []string {
	return []string{"genius.com", "www.genius.com"}
}

var reGeniusVideo = regexp.MustCompile(`/videos/([a-zA-Z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGeniusVideo.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGeniusVideo.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь slug Genius из %s", u)
	}
	slug := m[1]
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Genius page: %w", err)
	}
	return ParseVideoHTML(htmlDoc, slug, u.String())
}

var reGeniusPreloaded = regexp.MustCompile(`window\.__PRELOADED_STATE__\s*=\s*(\{.*?\});`)

type geniusState struct {
	Video struct {
		ID          json.Number `json:"id"`
		Title       string      `json:"title"`
		Description string      `json:"description"`
		PosterURL   string      `json:"poster_image_url"`
		ProviderID  string      `json:"provider_id"`
		StreamURL   string      `json:"stream_url"`
		Author      string      `json:"author"`
	} `json:"video"`
}

// ParseVideoHTML извлекает видеопоток Genius из __PRELOADED_STATE__ или OpenGraph.
func ParseVideoHTML(htmlDoc, slug, pageURL string) (*model.VideoInfo, error) {
	info := &model.VideoInfo{
		ID:          slug,
		Title:       extractor.OGSearchTitle(htmlDoc),
		Description: extractor.OGSearchDescription(htmlDoc),
		Thumbnail:   extractor.OGSearchThumbnail(htmlDoc),
		Uploader:    "Genius",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "genius",
	}
	if m := reGeniusPreloaded.FindStringSubmatch(htmlDoc); m != nil {
		var st geniusState
		if err := json.Unmarshal([]byte(m[1]), &st); err == nil {
			if st.Video.ID.String() != "" {
				info.ID = st.Video.ID.String()
			}
			if st.Video.Title != "" {
				info.Title = st.Video.Title
			}
			if st.Video.Description != "" {
				info.Description = st.Video.Description
			}
			if st.Video.PosterURL != "" {
				info.Thumbnail = st.Video.PosterURL
			}
			if st.Video.Author != "" {
				info.Uploader = st.Video.Author
			}
			if st.Video.StreamURL != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "hls",
					URL:      st.Video.StreamURL,
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			} else if st.Video.ProviderID != "" {
				info.Formats = append(info.Formats, model.Format{
					ID:       "provider",
					URL:      "https://content.jwplatform.com/manifests/" + st.Video.ProviderID + ".m3u8",
					Ext:      "mp4",
					Protocol: "m3u8",
					HasVideo: true,
					HasAudio: true,
					Quality:  11080,
				})
			}
		}
	}
	if len(info.Formats) == 0 {
		if v := extractor.OGSearchVideoURL(htmlDoc); v != "" {
			info.Formats = append(info.Formats, model.Format{
				ID:       "og-video",
				URL:      v,
				Ext:      "mp4",
				Protocol: "https",
				HasVideo: true,
				HasAudio: true,
				Quality:  10720,
			})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопоток Genius %s не найден", slug)
	}
	return info, nil
}
