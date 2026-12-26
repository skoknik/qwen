// Package byutv — экстрактор BYUtv byutv.org (1-to-1 аналог yt_dlp/extractor/byutv.py).
package byutv

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "byutv" }

func (e *Extractor) Domains() []string {
	return []string{"byutv.org", "www.byutv.org"}
}

var reBYUPlayer = regexp.MustCompile(`/player/([0-9a-fA-F-]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBYUPlayer.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBYUPlayer.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID BYUtv из %s", u)
	}
	id := m[1]
	apiURL := "https://api.byutv.org/api3/catalog/getvideosforcontent?contentid=" + url.QueryEscape(id) + "&channel=byutv&x-byutv-context=web$US"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("BYUtv API: %w", err)
	}
	return ParseContentJSON(raw, id, u.String())
}

type byuContent struct {
	ContentID   string `json:"contentId"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Length      string `json:"length"`
	ImageURL    string `json:"imageThumbnail"`
	VideoURL    string `json:"videoUrl"`
	HLSURL      string `json:"hlsUrl"`
	DASHURL     string `json:"dashUrl"`
	Captions    []struct {
		Lang string `json:"language"`
		URL  string `json:"url"`
	} `json:"captions"`
}

func parseHMS(s string) float64 {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) == 3 {
		h, _ := strconv.Atoi(parts[0])
		m, _ := strconv.Atoi(parts[1])
		sec, _ := strconv.Atoi(parts[2])
		return float64(h*3600 + m*60 + sec)
	}
	if len(parts) == 2 {
		m, _ := strconv.Atoi(parts[0])
		sec, _ := strconv.Atoi(parts[1])
		return float64(m*60 + sec)
	}
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v
}

// ParseContentJSON разбирает JSON каталога api.byutv.org.
func ParseContentJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var c byuContent
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("разбор JSON BYUtv: %w", err)
	}
	id := c.ContentID
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       c.Title,
		Description: c.Description,
		Duration:    parseHMS(c.Length),
		Thumbnail:   c.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "byutv",
	}
	if c.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "hls", URL: c.HLSURL, ManifestURL: c.HLSURL,
			Ext: "mp4", Protocol: "m3u8", HasVideo: true, HasAudio: true, Quality: 10800,
		})
	}
	if c.DASHURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "dash", URL: c.DASHURL, ManifestURL: c.DASHURL,
			Ext: "mp4", Protocol: "dash", HasVideo: true, HasAudio: true, Quality: 10720,
		})
	}
	if c.VideoURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID: "mp4", URL: c.VideoURL,
			Ext: "mp4", Protocol: "https", HasVideo: true, HasAudio: true, Quality: 10700,
		})
	}
	for _, cap := range c.Captions {
		if cap.URL != "" {
			info.Subtitles = append(info.Subtitles, model.Subtitle{Lang: cap.Lang, URL: cap.URL, Ext: "vtt"})
		}
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки BYUtv %s не найдены", id)
	}
	return info, nil
}
