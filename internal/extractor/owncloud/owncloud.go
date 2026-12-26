// Package owncloud — экстрактор ownCloud / Nextcloud (1-to-1 аналог yt_dlp/extractor/owncloud.py).
package owncloud

import (
	"context"
	"fmt"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "owncloud" }

func (e *Extractor) Domains() []string {
	return []string{"owncloud.com", "demo.owncloud.com", "nextcloud.com"}
}

var reOwnCloudShare = regexp.MustCompile(`/(?:index\.php/)?s/([A-Za-z0-9]+)`)
var reOwnCloudFilename = regexp.MustCompile(`id=["']filename["'][^>]+value=["']([^"']+)["']`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reOwnCloudShare.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reOwnCloudShare.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь токен ownCloud из %s", u)
	}
	page, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка ownCloud: %w", err)
	}
	return ParseShareHTML(page, m[1], u.Scheme+"://"+u.Host, u.String())
}

// ParseShareHTML извлекает прямую ссылку на скачивание и имя файла ownCloud/Nextcloud.
func ParseShareHTML(html []byte, token, baseURL, pageURL string) (*model.VideoInfo, error) {
	title := token
	if fm := reOwnCloudFilename.FindSubmatch(html); fm != nil {
		title = string(fm[1])
	}
	ext := "mp4"
	if em := regexp.MustCompile(`\.([A-Za-z0-9]{2,4})$`).FindStringSubmatch(title); em != nil {
		ext = em[1]
	}
	dlURL := baseURL + "/s/" + token + "/download"
	return &model.VideoInfo{
		ID:         token,
		Title:      title,
		Uploader:   "ownCloud",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "owncloud",
		Formats: []model.Format{{
			ID:       "direct",
			URL:      dlURL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
