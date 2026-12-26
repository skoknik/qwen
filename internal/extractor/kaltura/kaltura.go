// Package kaltura — экстрактор Kaltura Video Platform kaltura.com (1-to-1 аналог yt_dlp/extractor/kaltura.py).
package kaltura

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

func (e *Extractor) Name() string { return "kaltura" }

func (e *Extractor) Domains() []string {
	return []string{"cdnapisec.kaltura.com", "kaltura.com", "cdnapi.kaltura.com"}
}

var (
	reKalturaPartner = regexp.MustCompile(`/p/(\d+)`)
	reKalturaEntry   = regexp.MustCompile(`entry_id=([01]_[a-z0-9]+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKalturaPartner.MatchString(u.Path) && (u.Query().Get("entry_id") != "" || reKalturaEntry.MatchString(u.RawQuery))
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	pm := reKalturaPartner.FindStringSubmatch(u.Path)
	entryID := u.Query().Get("entry_id")
	if pm == nil || entryID == "" {
		return nil, fmt.Errorf("не удалось извлечь partnerId/entryId Kaltura из %s", u)
	}
	partnerID := pm[1]
	apiURL := fmt.Sprintf("https://cdnapisec.kaltura.com/api_v3/service/baseentry/action/getContextData?format=1&entryId=%s&partnerId=%s", url.QueryEscape(entryID), partnerID)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Kaltura API: %w", err)
	}
	return ParseContextData(raw, partnerID, entryID, u.String())
}

type kalturaContext struct {
	Entry struct {
		ID           string `json:"id"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		Duration     int    `json:"duration"`
		ThumbnailURL string `json:"thumbnailUrl"`
		UserID       string `json:"userId"`
	} `json:"entry"`
	FlavorAssets []struct {
		ID      string `json:"id"`
		Width   int    `json:"width"`
		Height  int    `json:"height"`
		Bitrate int    `json:"bitrate"`
		FileExt string `json:"fileExt"`
	} `json:"flavorAssets"`
}

// ParseContextData разбирает JSON Kaltura baseentry.getContextData.
func ParseContextData(data []byte, partnerID, entryID, pageURL string) (*model.VideoInfo, error) {
	var kc kalturaContext
	if err := json.Unmarshal(data, &kc); err != nil {
		return nil, fmt.Errorf("разбор JSON Kaltura: %w", err)
	}
	info := &model.VideoInfo{
		ID:          entryID,
		Title:       kc.Entry.Name,
		Description: kc.Entry.Description,
		Uploader:    kc.Entry.UserID,
		Duration:    float64(kc.Entry.Duration),
		Thumbnail:   kc.Entry.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kaltura",
	}
	for _, f := range kc.FlavorAssets {
		if f.ID == "" {
			continue
		}
		ext := f.FileExt
		if ext == "" {
			ext = "mp4"
		}
		streamURL := fmt.Sprintf("https://cdnapisec.kaltura.com/p/%s/sp/%s00/playManifest/entryId/%s/flavorId/%s/format/url/protocol/https/a.%s", partnerID, partnerID, entryID, f.ID, ext)
		info.Formats = append(info.Formats, model.Format{
			ID:       f.ID,
			URL:      streamURL,
			Ext:      ext,
			Protocol: "https",
			Width:    f.Width,
			Height:   f.Height,
			TBR:      float64(f.Bitrate),
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + f.Height,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Kaltura %s не найдены", entryID)
	}
	return info, nil
}
