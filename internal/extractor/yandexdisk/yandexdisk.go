// Package yandexdisk — экстрактор Яндекс.Диска (1-to-1 аналог yt_dlp/extractor/yandexdisk.py).
package yandexdisk

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "yandexdisk" }

func (e *Extractor) Domains() []string {
	return []string{"disk.yandex.ru", "disk.yandex.com", "yadi.sk"}
}

var rePublicKey = regexp.MustCompile(`^/(?:i|d)/([A-Za-z0-9_-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePublicKey.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	apiURL := "https://cloud-api.yandex.net/v1/disk/public/resources?public_key=" + url.QueryEscape(u.String())
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("запрос к API Яндекс.Диска: %w", err)
	}
	return ParseResource(raw, u.String())
}

type ydResource struct {
	Name      string `json:"name"`
	PublicKey string `json:"public_key"`
	ResourceID string `json:"resource_id"`
	File      string `json:"file"`
	MimeType  string `json:"mime_type"`
	Size      int64  `json:"size"`
	Preview   string `json:"preview"`
	Sizes     []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"sizes"`
}

// ParseResource разбирает JSON ответа /v1/disk/public/resources.
func ParseResource(data []byte, pageURL string) (*model.VideoInfo, error) {
	var res ydResource
	if err := json.Unmarshal(data, &res); err != nil {
		return nil, fmt.Errorf("разбор JSON Яндекс.Диска: %w", err)
	}
	if res.File == "" {
		return nil, fmt.Errorf("прямая ссылка на файл не найдена (возможно это папка)")
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(res.Name)), ".")
	if ext == "" {
		ext = "mp4"
	}
	id := res.ResourceID
	if id == "" {
		id = res.Name
	}
	isAudio := strings.HasPrefix(res.MimeType, "audio/")
	return &model.VideoInfo{
		ID:         id,
		Title:      strings.TrimSuffix(res.Name, filepath.Ext(res.Name)),
		Thumbnail:  res.Preview,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "yandexdisk",
		Formats: []model.Format{
			{
				ID:       "source",
				URL:      res.File,
				Ext:      ext,
				MIMEType: res.MimeType,
				Filesize: res.Size,
				Protocol: "https",
				HasVideo: !isAudio,
				HasAudio: true,
				Quality:  11000,
				Label:    "original",
			},
		},
	}, nil
}
