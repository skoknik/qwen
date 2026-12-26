// Package reddit — экстрактор видео Reddit / v.redd.it (аналог yt_dlp/extractor/reddit.py).
package reddit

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

func (e *Extractor) Name() string      { return "reddit" }
func (e *Extractor) Domains() []string { return []string{"reddit.com", "old.reddit.com", "v.redd.it"} }

var rePost = regexp.MustCompile(`/r/[^/]+/comments/([a-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return strings.Contains(u.Host, "v.redd.it") || rePost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	cleanPath := strings.TrimSuffix(u.Path, "/")
	jsonURL := "https://www.reddit.com" + cleanPath + ".json?raw_json=1"
	raw, err := opts.Client.GetContext(ctx, jsonURL, map[string]string{
		"Accept": "application/json",
	})
	if err != nil {
		return nil, fmt.Errorf("запрос Reddit JSON: %w", err)
	}
	return ParsePostJSON(raw, u.String())
}

// ParsePostJSON разбирает JSON поста Reddit и извлекает видео + аудиодорожку v.redd.it.
func ParsePostJSON(data []byte, pageURL string) (*model.VideoInfo, error) {
	var listings []struct {
		Data struct {
			Children []struct {
				Data struct {
					ID          string `json:"id"`
					Title       string `json:"title"`
					Author      string `json:"author"`
					Thumbnail   string `json:"thumbnail"`
					SecureMedia struct {
						RedditVideo *struct {
							FallbackURL string  `json:"fallback_url"`
							HLSURL      string  `json:"hls_url"`
							Width       int     `json:"width"`
							Height      int     `json:"height"`
							Duration    float64 `json:"duration"`
							HasAudio    bool    `json:"has_audio"`
						} `json:"reddit_video"`
					} `json:"secure_media"`
				} `json:"data"`
			} `json:"children"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &listings); err != nil {
		return nil, fmt.Errorf("разбор JSON Reddit: %w", err)
	}
	if len(listings) == 0 || len(listings[0].Data.Children) == 0 {
		return nil, fmt.Errorf("пост Reddit не найден")
	}
	post := listings[0].Data.Children[0].Data
	rv := post.SecureMedia.RedditVideo
	if rv == nil {
		return nil, fmt.Errorf("в посте Reddit нет встроенного видео")
	}

	info := &model.VideoInfo{
		ID:         post.ID,
		Title:      post.Title,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "reddit",
		Duration:   rv.Duration,
		Uploader:   post.Author,
		Thumbnail:  post.Thumbnail,
	}

	if rv.FallbackURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:         fmt.Sprintf("dash-%dp", rv.Height),
			URL:        rv.FallbackURL,
			Ext:        "mp4",
			VCodec:     "h264",
			ACodec:     "none",
			Protocol:   "https",
			Width:      rv.Width,
			Height:     rv.Height,
			HasVideo:   true,
			HasAudio:   false,
			IsAdaptive: true,
			Quality:    10000 + rv.Height,
			Label:      fmt.Sprintf("%dp video only", rv.Height),
		})
		// Стандартный URL аудиопотока v.redd.it рядом с DASH_<height>.mp4
		if idx := strings.LastIndex(rv.FallbackURL, "/"); idx > 0 {
			audioURL := rv.FallbackURL[:idx+1] + "DASH_AUDIO_128.mp4"
			info.Formats = append(info.Formats, model.Format{
				ID:         "dash-audio-128",
				URL:        audioURL,
				Ext:        "m4a",
				VCodec:     "none",
				ACodec:     "aac",
				Protocol:   "https",
				HasVideo:   false,
				HasAudio:   true,
				IsAdaptive: true,
				TBR:        128,
				Quality:    -870,
				Label:      "audio only (aac 128k)",
			})
		}
	}
	if rv.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls",
			URL:         rv.HLSURL,
			ManifestURL: rv.HLSURL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			Width:       rv.Width,
			Height:      rv.Height,
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10000 + rv.Height + 150,
			Label:       "HLS muxed",
		})
	}
	return info, nil
}
