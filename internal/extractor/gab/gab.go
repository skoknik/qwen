// Package gab — экстрактор Gab / GabTV gab.com / tv.gab.com (1-to-1 аналог yt_dlp/extractor/gab.py).
package gab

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

func (e *Extractor) Name() string { return "gab" }

func (e *Extractor) Domains() []string {
	return []string{"gab.com", "www.gab.com", "tv.gab.com"}
}

var reGabPost = regexp.MustCompile(`/(?:posts|watch)/([a-zA-Z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reGabPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reGabPost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Gab из %s", u)
	}
	id := m[1]
	apiURL := "https://gab.com/api/v1/statuses/" + url.PathEscape(id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Gab API: %w", err)
	}
	return ParseStatusJSON(raw, id, u.String())
}

type gabStatus struct {
	ID      string `json:"id"`
	Content string `json:"content"`
	Account struct {
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
	} `json:"account"`
	MediaAttachments []struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		URL        string `json:"url"`
		PreviewURL string `json:"preview_url"`
	} `json:"media_attachments"`
}

// ParseStatusJSON разбирает JSON статуса Gab api/v1/statuses/<id>.
func ParseStatusJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var st gabStatus
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("разбор JSON Gab: %w", err)
	}
	id := st.ID
	if id == "" {
		id = fallbackID
	}
	uploader := st.Account.DisplayName
	if uploader == "" {
		uploader = st.Account.Username
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       "Gab post " + id,
		Description: st.Content,
		Uploader:    uploader,
		UploaderID:  st.Account.Username,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "gab",
	}
	for i, ma := range st.MediaAttachments {
		if ma.URL == "" {
			continue
		}
		if info.Thumbnail == "" {
			info.Thumbnail = ma.PreviewURL
		}
		fid := ma.ID
		if fid == "" {
			fid = fmt.Sprintf("gab-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      ma.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеовложения Gab %s не найдены", id)
	}
	return info, nil
}
