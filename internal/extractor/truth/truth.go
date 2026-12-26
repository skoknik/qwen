// Package truth — экстрактор Truth Social truthsocial.com (1-to-1 аналог yt_dlp/extractor/truth.py).
package truth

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

func (e *Extractor) Name() string { return "truth" }

func (e *Extractor) Domains() []string {
	return []string{"truthsocial.com", "www.truthsocial.com"}
}

var reTruthPost = regexp.MustCompile(`/posts/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reTruthPost.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTruthPost.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID поста Truth Social из %s", u)
	}
	id := m[1]
	apiURL := "https://truthsocial.com/api/v1/statuses/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Truth Social API: %w", err)
	}
	return ParseStatusJSON(raw, id, u.String())
}

type truthStatus struct {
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

// ParseStatusJSON разбирает JSON статуса Truth Social api/v1/statuses/<id>.
func ParseStatusJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var st truthStatus
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("разбор JSON Truth Social: %w", err)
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
		Title:       "Truth Social " + id,
		Description: st.Content,
		Uploader:    uploader,
		UploaderID:  st.Account.Username,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "truth",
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
			fid = fmt.Sprintf("truth-%d", i)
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
		return nil, fmt.Errorf("медиапотоки Truth Social %s не найдены", id)
	}
	return info, nil
}
