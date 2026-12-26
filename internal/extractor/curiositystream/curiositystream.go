// Package curiositystream — экстрактор CuriosityStream curiositystream.com (1-to-1 аналог yt_dlp/extractor/curiositystream.py).
package curiositystream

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

func (e *Extractor) Name() string { return "curiositystream" }

func (e *Extractor) Domains() []string {
	return []string{"curiositystream.com", "www.curiositystream.com", "app.curiositystream.com"}
}

var reCuriosityID = regexp.MustCompile(`/(?:video|series)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reCuriosityID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reCuriosityID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID CuriosityStream из %s", u)
	}
	id := m[1]
	apiURL := "https://api.curiositystream.com/v1/media/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("CuriosityStream API: %w", err)
	}
	return ParseMediaJSON(raw, id, u.String())
}

type curiosityResp struct {
	Data struct {
		ID          json.Number `json:"id"`
		Title       string      `json:"title"`
		Description string      `json:"description"`
		Duration    float64     `json:"duration"`
		ImageLarge  string      `json:"image_large"`
		Producer    string      `json:"producer"`
		Encodings   []struct {
			MasterPlaylistURL string `json:"master_playlist_url"`
			EncodingID        string `json:"encoding_id"`
			Status            string `json:"status"`
		} `json:"encodings"`
		ClosedCaptions []struct {
			Code string `json:"code"`
			File string `json:"file"`
		} `json:"closed_captions"`
	} `json:"data"`
}

// ParseMediaJSON разбирает JSON api.curiositystream.com/v1/media/<id>.
func ParseMediaJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp curiosityResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON CuriosityStream: %w", err)
	}
	d := resp.Data
	id := d.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       d.Title,
		Description: d.Description,
		Uploader:    d.Producer,
		Duration:    d.Duration,
		Thumbnail:   d.ImageLarge,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "curiositystream",
	}
	for i, enc := range d.Encodings {
		if enc.MasterPlaylistURL == "" {
			continue
		}
		fid := enc.EncodingID
		if fid == "" {
			fid = fmt.Sprintf("hls-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      enc.MasterPlaylistURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for _, cc := range d.ClosedCaptions {
		if cc.File == "" {
			continue
		}
		info.Subtitles = append(info.Subtitles, model.Subtitle{
			Lang: cc.Code,
			URL:  cc.File,
			Ext:  "vtt",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки CuriosityStream %s не найдены", id)
	}
	return info, nil
}
