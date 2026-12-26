// Package box — экстрактор Box.com app.box.com (1-to-1 аналог yt_dlp/extractor/box.py).
package box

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

func (e *Extractor) Name() string { return "box" }

func (e *Extractor) Domains() []string {
	return []string{"box.com", "app.box.com", "www.box.com"}
}

var reBoxShared = regexp.MustCompile(`/(?:s/[a-zA-Z0-9]+/file/(\d+)|s/([a-zA-Z0-9]+)|file/(\d+))`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBoxShared.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBoxShared.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID файла Box из %s", u)
	}
	id := m[1]
	if id == "" {
		id = m[2]
	}
	if id == "" {
		id = m[3]
	}
	htmlDoc, err := extractor.DownloadWebpage(ctx, u.String(), opts, nil)
	if err != nil {
		return nil, fmt.Errorf("Box page: %w", err)
	}
	return ParsePageHTML(htmlDoc, id, u.String())
}

var reBoxPostStream = regexp.MustCompile(`Box\.postStreamData\s*=\s*(\{.*?\});`)

type boxPostStream struct {
	SharedItem struct {
		ID          json.Number `json:"id"`
		Name        string      `json:"name"`
		Size        int64       `json:"size"`
		DownloadURL string      `json:"downloadUrl"`
		StreamURL   string      `json:"streamUrl"`
	} `json:"/app-api/enduserapp/shared-item"`
}

// ParsePageHTML извлекает данные файла из Box.postStreamData.
func ParsePageHTML(htmlDoc, fallbackID, pageURL string) (*model.VideoInfo, error) {
	m := reBoxPostStream.FindStringSubmatch(htmlDoc)
	if m == nil {
		return nil, fmt.Errorf("Box.postStreamData %s не найден", fallbackID)
	}
	var ps boxPostStream
	if err := json.Unmarshal([]byte(m[1]), &ps); err != nil {
		return nil, fmt.Errorf("разбор JSON Box: %w", err)
	}
	it := ps.SharedItem
	id := it.ID.String()
	if id == "" {
		id = fallbackID
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(it.Name)), ".")
	if ext == "" {
		ext = "mp4"
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      it.Name,
		Uploader:   "Box",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "box",
	}
	if it.StreamURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      it.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if it.DownloadURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "original",
			URL:      it.DownloadURL,
			Ext:      ext,
			Filesize: it.Size,
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  11000,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("ссылки скачивания Box %s не найдены", id)
	}
	return info, nil
}
