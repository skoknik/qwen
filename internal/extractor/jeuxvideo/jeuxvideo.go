// Package jeuxvideo — экстрактор JeuxVideo.com (1-to-1 аналог yt_dlp/extractor/jeuxvideo.py).
package jeuxvideo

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

func (e *Extractor) Name() string { return "jeuxvideo" }

func (e *Extractor) Domains() []string {
	return []string{"jeuxvideo.com", "www.jeuxvideo.com"}
}

var reJVID = regexp.MustCompile(`/videos/(\d+)/`)
var reJVConfig = regexp.MustCompile(`data-src-video=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reJVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reJVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID JeuxVideo из %s", u)
	}
	id := m[1]
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка JeuxVideo: %w", err)
	}
	cfgURL := "https://www.jeuxvideo.com/contenu/medias/video.php?id=" + id
	if cm := reJVConfig.FindSubmatch(page); cm != nil {
		cfgURL = string(cm[1])
	}
	raw, err := opts.Client.GetContext(ctx, cfgURL, nil)
	if err != nil {
		return nil, fmt.Errorf("JeuxVideo config: %w", err)
	}
	return ParseConfigJSON(raw, id, u.String())
}

type jvConfig struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Image       string  `json:"image"`
	Sources     []struct {
		File  string `json:"file"`
		Label string `json:"label"`
	} `json:"sources"`
}

// ParseConfigJSON разбирает JSON конфигурации плеера JeuxVideo.
func ParseConfigJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var cfg jvConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("разбор JSON JeuxVideo: %w", err)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       cfg.Title,
		Description: cfg.Description,
		Duration:    cfg.Duration,
		Thumbnail:   cfg.Image,
		Uploader:    "JeuxVideo.com",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "jeuxvideo",
	}
	for i, s := range cfg.Sources {
		if s.File == "" {
			continue
		}
		fid := s.Label
		if fid == "" {
			fid = fmt.Sprintf("src-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.File,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720 - i*100,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки JeuxVideo %s не найдены", id)
	}
	return info, nil
}
