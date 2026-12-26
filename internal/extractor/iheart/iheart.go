// Package iheart — экстрактор iHeartRadio iheart.com (1-to-1 аналог yt_dlp/extractor/iheart.py).
package iheart

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "iheart" }

func (e *Extractor) Domains() []string {
	return []string{"iheart.com", "www.iheart.com"}
}

var (
	reIHeartEpisode = regexp.MustCompile(`/podcast/[^/]+-(\d+)/episode/[^/]+-(\d+)`)
	reIHeartLive    = regexp.MustCompile(`/live/[^/]+-(\d+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIHeartEpisode.MatchString(u.Path) || reIHeartLive.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	if m := reIHeartEpisode.FindStringSubmatch(u.Path); m != nil {
		podcastID, epID := m[1], m[2]
		apiURL := fmt.Sprintf("https://us.api.iheart.com/api/v3/podcast/podcasts/%s/episodes/%s", podcastID, epID)
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("iHeart episode API: %w", err)
		}
		return ParseEpisodeJSON(raw, epID, u.String())
	}
	if m := reIHeartLive.FindStringSubmatch(u.Path); m != nil {
		stationID := m[1]
		apiURL := "https://us.api.iheart.com/api/v2/content/liveStations/" + stationID
		raw, err := opts.Client.GetContext(ctx, apiURL, nil)
		if err != nil {
			return nil, fmt.Errorf("iHeart live API: %w", err)
		}
		return ParseStationJSON(raw, stationID, u.String())
	}
	return nil, fmt.Errorf("не удалось извлечь ID iHeartRadio из %s", u)
}

type iheartEpisodeResp struct {
	Episode struct {
		ID          json.Number `json:"id"`
		Title       string      `json:"title"`
		Description string      `json:"description"`
		MediaURL    string      `json:"mediaUrl"`
		Duration    float64     `json:"duration"`
		ImageURL    string      `json:"imageUrl"`
		PodcastName string      `json:"podcastName"`
	} `json:"episode"`
}

// ParseEpisodeJSON разбирает ответ API v3 для подкаст-эпизода iHeartRadio.
func ParseEpisodeJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp iheartEpisodeResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON эпизода iHeart: %w", err)
	}
	ep := resp.Episode
	id := ep.ID.String()
	if id == "" {
		id = fallbackID
	}
	if ep.MediaURL == "" {
		return nil, fmt.Errorf("аудиопоток iHeart %s не найден", id)
	}
	ext := "mp3"
	if strings.Contains(ep.MediaURL, ".m4a") {
		ext = "m4a"
	}
	return &model.VideoInfo{
		ID:          id,
		Title:       ep.Title,
		Description: ep.Description,
		Uploader:    ep.PodcastName,
		Duration:    ep.Duration,
		Thumbnail:   ep.ImageURL,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iheart",
		Formats: []model.Format{{
			ID:       "audio",
			URL:      ep.MediaURL,
			Ext:      ext,
			Protocol: "https",
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		}},
	}, nil
}

type iheartStationResp struct {
	Hits []struct {
		ID          json.Number       `json:"id"`
		Name        string            `json:"name"`
		Description string            `json:"description"`
		Logo        string            `json:"logo"`
		Streams     map[string]string `json:"streams"`
	} `json:"hits"`
}

// ParseStationJSON разбирает ответ API v2 для прямой радиостанции iHeartRadio.
func ParseStationJSON(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var resp iheartStationResp
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("разбор JSON станции iHeart: %w", err)
	}
	if len(resp.Hits) == 0 {
		return nil, fmt.Errorf("станция iHeart %s не найдена", fallbackID)
	}
	hit := resp.Hits[0]
	id := hit.ID.String()
	if id == "" {
		id = fallbackID
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       hit.Name,
		Description: hit.Description,
		Thumbnail:   hit.Logo,
		IsLive:      true,
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "iheart",
	}
	for key, streamURL := range hit.Streams {
		if streamURL == "" {
			continue
		}
		proto := "https"
		ext := "aac"
		if strings.Contains(key, "hls") || strings.Contains(streamURL, ".m3u8") {
			proto = "m3u8"
			ext = "m4a"
		} else if strings.Contains(key, "shoutcast") || strings.Contains(streamURL, ".mp3") {
			ext = "mp3"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       key,
			URL:      streamURL,
			Ext:      ext,
			Protocol: proto,
			HasVideo: false,
			HasAudio: true,
			Quality:  128,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки станции iHeart %s не найдены", id)
	}
	return info, nil
}
