// Package panopto — экстрактор Panopto (1-to-1 аналог yt_dlp/extractor/panopto.py).
package panopto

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

func (e *Extractor) Name() string { return "panopto" }

func (e *Extractor) Domains() []string {
	return []string{"panopto.com", "panopto.eu", "hosted.panopto.com"}
}

var rePanoptoID = regexp.MustCompile(`id=([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return rePanoptoID.MatchString(u.RawQuery)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := rePanoptoID.FindStringSubmatch(u.RawQuery)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Panopto из %s", u)
	}
	id := m[1]
	apiURL := fmt.Sprintf("https://%s/Panopto/Pages/Viewer/DeliveryInfo.aspx?deliveryId=%s&responseType=json", u.Host, id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Panopto DeliveryInfo API: %w", err)
	}
	return ParseDeliveryJSON(raw, id, u.String())
}

type panoptoResp struct {
	Delivery struct {
		SessionID   string  `json:"SessionPublicID"`
		SessionName string  `json:"SessionName"`
		Duration    float64 `json:"Duration"`
		Streams     []struct {
			StreamURL string `json:"StreamUrl"`
			Tag       string `json:"Tag"`
		} `json:"Streams"`
	} `json:"Delivery"`
}

// ParseDeliveryJSON разбирает DeliveryInfo JSON Panopto.
func ParseDeliveryJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp panoptoResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Panopto: %w", err)
	}
	d := resp.Delivery
	id := d.SessionID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      d.SessionName,
		Duration:   d.Duration,
		Uploader:   "Panopto",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "panopto",
	}
	for i, s := range d.Streams {
		if s.StreamURL == "" {
			continue
		}
		fid := s.Tag
		if fid == "" {
			fid = fmt.Sprintf("stream-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			URL:      s.StreamURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Panopto %s не найдены", id)
	}
	return info, nil
}
