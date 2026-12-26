// Package usanetwork — экстрактор USA Network usanetwork.com (1-to-1 аналог yt_dlp/extractor/usanetwork.py).
package usanetwork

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

func (e *Extractor) Name() string { return "usanetwork" }

func (e *Extractor) Domains() []string {
	return []string{"usanetwork.com", "www.usanetwork.com"}
}

var reUSAID = regexp.MustCompile(`/videos?/[^/?#]+/(\d{6,})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reUSAID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reUSAID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID USA Network из %s", u)
	}
	id := m[1]
	apiURL := "https://link.theplatform.com/s/HNK2IC/media/guid/2410887629/" + id + "?format=SMIL&manifest=m3u"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("USA Network API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type usaResp struct {
	GUID        string  `json:"guid"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Duration    float64 `json:"duration"`
	Series      string  `json:"show"`
	HLSURL      string  `json:"hlsUrl"`
}

// ParseMediaJSON разбирает JSON видео USA Network.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp usaResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON USA Network: %w", err)
	}
	id := resp.GUID
	if id == "" {
		id = fallbackID
	}
	if resp.HLSURL == "" {
		return nil, fmt.Errorf("поток USA Network %s не найден", id)
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       resp.Title,
		Description: resp.Description,
		Duration:    resp.Duration,
		Series:      resp.Series,
		Uploader:    "USA Network",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "usanetwork",
		Formats: []model.Format{{
			ID:       "hls",
			URL:      resp.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		}},
	}, nil
}
