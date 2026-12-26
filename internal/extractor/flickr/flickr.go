// Package flickr — экстрактор Flickr Videos flickr.com (1-to-1 аналог yt_dlp/extractor/flickr.py).
package flickr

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

func (e *Extractor) Name() string { return "flickr" }

func (e *Extractor) Domains() []string {
	return []string{"flickr.com", "www.flickr.com"}
}

var reFlickrPhotoID = regexp.MustCompile(`/photos/([^/]+)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reFlickrPhotoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reFlickrPhotoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Flickr из %s", u)
	}
	user, id := m[1], m[2]
	apiURL := fmt.Sprintf("https://api.flickr.com/services/rest?method=flickr.video.getStreamInfo&photo_id=%s&format=json&nojsoncallback=1", id)
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Flickr video API: %w", err)
	}
	return ParseStreamJSON(raw, id, user, u.String())
}

type flickrStreamResp struct {
	Streams struct {
		Stream []struct {
			Type    string `json:"type"`
			Content string `json:"_content"`
		} `json:"stream"`
	} `json:"streams"`
}

// ParseStreamJSON разбирает ответ flickr.video.getStreamInfo.
func ParseStreamJSON(data []byte, id, user, pageURL string) (*model.VideoInfo, error) {
	var resp flickrStreamResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON Flickr: %w", err)
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      "Flickr Video " + id,
		Uploader:   user,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "flickr",
	}
	for i, s := range resp.Streams.Stream {
		if s.Content == "" {
			continue
		}
		proto := "https"
		if s.Type == "appletv" || s.Type == "hls" {
			proto = "m3u8"
		}
		q := 10720
		if s.Type == "1080p" || s.Type == "orig" {
			q = 11080
		}
		fid := s.Type
		if fid == "" {
			fid = fmt.Sprintf("flickr-%d", i)
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fid,
			Label:    s.Type,
			URL:      s.Content,
			Ext:      "mp4",
			Protocol: proto,
			HasVideo: true,
			HasAudio: true,
			Quality:  q,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("видеопотоки Flickr %s не найдены", id)
	}
	return info, nil
}
