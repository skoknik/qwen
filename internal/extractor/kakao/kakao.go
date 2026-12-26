// Package kakao — экстрактор KakaoTV tv.kakao.com (1-to-1 аналог yt_dlp/extractor/kakao.py).
package kakao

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

func (e *Extractor) Name() string { return "kakao" }

func (e *Extractor) Domains() []string {
	return []string{"tv.kakao.com", "play-tv.kakao.com"}
}

var reKakaoID = regexp.MustCompile(`/(?:cliplink|v)/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reKakaoID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reKakaoID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID KakaoTV из %s", u)
	}
	id := m[1]
	apiURL := "https://tv.kakao.com/katz/v2/ft/cliplink/" + id + "/readyNplay?player=monet_html5&profile=HIGH"
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("KakaoTV API: %w", err)
	}
	return ParseReadyNPlay(raw, id, u.String())
}

type kakaoReady struct {
	ClipLink struct {
		DisplayTitle string `json:"displayTitle"`
		Channel      struct {
			Name string `json:"name"`
		} `json:"channel"`
		Clip struct {
			Title        string `json:"title"`
			Description  string `json:"description"`
			Duration     int    `json:"duration"`
			ThumbnailURL string `json:"thumbnailUrl"`
		} `json:"clip"`
	} `json:"clipLink"`
	VideoLocation struct {
		URL     string `json:"url"`
		Profile string `json:"profile"`
	} `json:"videoLocation"`
}

// ParseReadyNPlay разбирает JSON KakaoTV readyNplay.
func ParseReadyNPlay(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var k kakaoReady
	if err := json.Unmarshal(data, &k); err != nil {
		return nil, fmt.Errorf("разбор JSON KakaoTV: %w", err)
	}
	title := k.ClipLink.DisplayTitle
	if title == "" {
		title = k.ClipLink.Clip.Title
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       title,
		Description: k.ClipLink.Clip.Description,
		Uploader:    k.ClipLink.Channel.Name,
		Duration:    float64(k.ClipLink.Clip.Duration),
		Thumbnail:   k.ClipLink.Clip.ThumbnailURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "kakao",
	}
	if k.VideoLocation.URL != "" {
		prof := k.VideoLocation.Profile
		if prof == "" {
			prof = "kakao"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       prof,
			URL:      k.VideoLocation.URL,
			Ext:      "mp4",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки KakaoTV %s не найдены", id)
	}
	return info, nil
}
