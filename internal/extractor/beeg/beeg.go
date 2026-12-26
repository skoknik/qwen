// Package beeg — экстрактор Beeg beeg.com (1-to-1 аналог yt_dlp/extractor/beeg.py).
package beeg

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

func (e *Extractor) Name() string { return "beeg" }

func (e *Extractor) Domains() []string {
	return []string{"beeg.com", "www.beeg.com"}
}

var reBeegID = regexp.MustCompile(`^/(-?\d{6,})(?:/|$)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBeegID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBeegID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Beeg из %s", u)
	}
	id := m[1]
	apiURL := "https://store.externulls.com/facts/file/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Beeg API: %w", err)
	}
	return ParseFactJSON(raw, id, u.String())
}

type beegResp struct {
	File struct {
		ID   int64 `json:"id"`
		Data []struct {
			Title string `json:"cd_value"`
		} `json:"data"`
		Stuff struct {
			Duration float64 `json:"sf_duration"`
		} `json:"stuff"`
		HLSResources map[string]string `json:"hls_resources"`
	} `json:"file"`
}

// ParseFactJSON разбирает JSON API Beeg.
func ParseFactJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp beegResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Beeg: %w", err)
	}
	id := fallbackID
	if resp.File.ID > 0 {
		id = fmt.Sprintf("%d", resp.File.ID)
	}
	title := "Beeg " + id
	if len(resp.File.Data) > 0 && resp.File.Data[0].Title != "" {
		title = resp.File.Data[0].Title
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      title,
		Duration:   resp.File.Stuff.Duration,
		AgeLimit:   18,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "beeg",
	}
	for key, res := range resp.File.HLSResources {
		if res == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       key,
			URL:      "https://video.beeg.com/" + res,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Beeg %s не найдены", id)
	}
	return info, nil
}
