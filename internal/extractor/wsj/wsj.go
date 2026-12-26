// Package wsj — экстрактор The Wall Street Journal wsj.com (1-to-1 аналог yt_dlp/extractor/wsj.py).
package wsj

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

func (e *Extractor) Name() string { return "wsj" }

func (e *Extractor) Domains() []string {
	return []string{"wsj.com", "www.wsj.com", "video-api.wsj.com"}
}

var reWSJGUID = regexp.MustCompile(`/([0-9A-F]{8}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{4}-[0-9A-F]{12})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reWSJGUID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reWSJGUID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь GUID WSJ из %s", u)
	}
	guid := m[1]
	apiURL := "https://video-api.shdsvc.dowjones.io/api/legacy/find-all-videos?type=guid&query=" + url.QueryEscape(guid) + "&fields=guid,name,description,duration,hls,thumbnailURL,videoMP4List"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("WSJ API: %w", err)
	}
	return ParseVideoJSON(raw, guid, u.String())
}

type wsjResp struct {
	Items []struct {
		GUID         string  `json:"guid"`
		Name         string  `json:"name"`
		Description  string  `json:"description"`
		Duration     float64 `json:"duration"`
		HLS          string  `json:"hls"`
		ThumbnailURL string  `json:"thumbnailURL"`
		MP4List      []struct {
			URL     string `json:"url"`
			Width   int    `json:"width"`
			Height  int    `json:"height"`
			Bitrate int    `json:"bitrate"`
		} `json:"videoMP4List"`
	} `json:"items"`
}

// ParseVideoJSON разбирает JSON video-api.shdsvc.dowjones.io для WSJ.
func ParseVideoJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp wsjResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON WSJ: %w", err)
	}
	if len(resp.Items) == 0 {
		return nil, fmt.Errorf("видео WSJ %s не найдено", fallbackID)
	}
	it := resp.Items[0]
	id := it.GUID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       it.Name,
		Description: it.Description,
		Duration:    it.Duration,
		Thumbnail:   it.ThumbnailURL,
		Uploader:    "Wall Street Journal",
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "wsj",
	}
	if it.HLS != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "hls",
			URL:      it.HLS,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	for i, mp4 := range it.MP4List {
		if mp4.URL == "" {
			continue
		}
		q := 10000 + mp4.Height
		if mp4.Height == 0 {
			q = 10720
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("mp4-%d", i),
			URL:      mp4.URL,
			Ext:      "mp4",
			Protocol: "https",
			Width:    mp4.Width,
			Height:   mp4.Height,
			TBR:      float64(mp4.Bitrate),
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки WSJ %s не найдены", id)
	}
	return info, nil
}
