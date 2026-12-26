// Package twitch — экстрактор Twitch VOD и клипов через GQL API (аналог yt_dlp/extractor/twitch.py).
package twitch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

// Публичный веб Client-ID Twitch (как в yt_dlp/extractor/twitch.py).
const publicClientID = "kimne78kx3ncx6brgo4mv6wki5h1ko"

type Extractor struct{}

func (e *Extractor) Name() string      { return "twitch" }
func (e *Extractor) Domains() []string { return []string{"twitch.tv", "clips.twitch.tv"} }

var (
	reVOD  = regexp.MustCompile(`twitch\.tv/videos/(\d+)`)
	reClip = regexp.MustCompile(`(?:clips\.twitch\.tv/|twitch\.tv/[^/]+/clip/)([A-Za-z0-9_-]+)`)
)

func (e *Extractor) Accept(u *url.URL) bool {
	s := u.String()
	return reVOD.MatchString(s) || reClip.MatchString(s)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	raw := u.String()
	if m := reVOD.FindStringSubmatch(raw); m != nil {
		return e.extractVOD(ctx, m[1], opts)
	}
	if m := reClip.FindStringSubmatch(raw); m != nil {
		return e.extractClip(ctx, m[1], opts)
	}
	return nil, fmt.Errorf("неподдерживаемый URL Twitch: %s", raw)
}

func (e *Extractor) extractVOD(ctx context.Context, vodID string, opts *extractor.Options) (*model.VideoInfo, error) {
	query := map[string]any{
		"query": `query($id: ID!) {
			video(id: $id) {
				id title lengthSeconds previewThumbnailURL
				owner { displayName login }
			}
			videoPlaybackAccessToken(id: $id, params: {platform: "web", playerBackend: "mediaplayer", playerType: "site"}) {
				value signature
			}
		}`,
		"variables": map[string]any{"id": vodID},
	}
	data, err := postGQL(opts, query)
	if err != nil {
		return nil, err
	}
	return ParseVODResponse(data, vodID)
}

func (e *Extractor) extractClip(ctx context.Context, slug string, opts *extractor.Options) (*model.VideoInfo, error) {
	query := map[string]any{
		"query": `query($slug: ID!) {
			clip(slug: $slug) {
				id slug title durationSeconds thumbnailURL
				broadcaster { displayName }
				videoQualities { quality sourceURL frameRate }
				playbackAccessToken(params: {platform: "web", playerType: "embed"}) {
					signature value
				}
			}
		}`,
		"variables": map[string]any{"slug": slug},
	}
	data, err := postGQL(opts, query)
	if err != nil {
		return nil, err
	}
	return ParseClipResponse(data, slug)
}

func postGQL(opts *extractor.Options, payload map[string]any) ([]byte, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	resp, err := opts.Client.DoWithHeaders(http.MethodPost, "https://gql.twitch.tv/gql", bytes.NewReader(b), map[string]string{
		"Client-ID":    publicClientID,
		"Content-Type": "application/json",
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("twitch gql HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// ParseVODResponse разбирает ответ Twitch GQL для VOD и формирует URL master HLS плейлиста.
func ParseVODResponse(data []byte, vodID string) (*model.VideoInfo, error) {
	var resp struct {
		Data struct {
			Video struct {
				ID            string  `json:"id"`
				Title         string  `json:"title"`
				LengthSeconds float64 `json:"lengthSeconds"`
				ThumbnailURL  string  `json:"previewThumbnailURL"`
				Owner         struct {
					DisplayName string `json:"displayName"`
				} `json:"owner"`
			} `json:"video"`
			Token struct {
				Value     string `json:"value"`
				Signature string `json:"signature"`
			} `json:"videoPlaybackAccessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	if resp.Data.Token.Signature == "" || resp.Data.Token.Value == "" {
		return nil, fmt.Errorf("twitch: не получен токен доступа к VOD %s", vodID)
	}
	q := url.Values{}
	q.Set("allow_source", "true")
	q.Set("sig", resp.Data.Token.Signature)
	q.Set("token", resp.Data.Token.Value)
	m3u8 := fmt.Sprintf("https://usher.ttvnw.net/vod/%s.m3u8?%s", vodID, q.Encode())

	return &model.VideoInfo{
		ID:         vodID,
		Title:      resp.Data.Video.Title,
		URL:        "https://www.twitch.tv/videos/" + vodID,
		WebpageURL: "https://www.twitch.tv/videos/" + vodID,
		Extractor:  "twitch:vod",
		Duration:   resp.Data.Video.LengthSeconds,
		Uploader:   resp.Data.Video.Owner.DisplayName,
		Thumbnail:  resp.Data.Video.ThumbnailURL,
		Formats: []model.Format{{
			ID:          "hls-source",
			URL:         m3u8,
			ManifestURL: m3u8,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     11000,
			Label:       "Twitch VOD HLS",
		}},
	}, nil
}

// ParseClipResponse разбирает ответ Twitch GQL для клипа.
func ParseClipResponse(data []byte, slug string) (*model.VideoInfo, error) {
	var resp struct {
		Data struct {
			Clip struct {
				Slug            string  `json:"slug"`
				Title           string  `json:"title"`
				DurationSeconds float64 `json:"durationSeconds"`
				ThumbnailURL    string  `json:"thumbnailURL"`
				Broadcaster     struct {
					DisplayName string `json:"displayName"`
				} `json:"broadcaster"`
				VideoQualities []struct {
					Quality   string  `json:"quality"`
					SourceURL string  `json:"sourceURL"`
					FrameRate float64 `json:"frameRate"`
				} `json:"videoQualities"`
				Token struct {
					Signature string `json:"signature"`
					Value     string `json:"value"`
				} `json:"playbackAccessToken"`
			} `json:"clip"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	c := resp.Data.Clip
	if len(c.VideoQualities) == 0 {
		return nil, fmt.Errorf("twitch: клип %s не найден", slug)
	}
	info := &model.VideoInfo{
		ID:         slug,
		Title:      c.Title,
		URL:        "https://clips.twitch.tv/" + slug,
		WebpageURL: "https://clips.twitch.tv/" + slug,
		Extractor:  "twitch:clip",
		Duration:   c.DurationSeconds,
		Uploader:   c.Broadcaster.DisplayName,
		Thumbnail:  c.ThumbnailURL,
	}
	for _, vq := range c.VideoQualities {
		signedURL := vq.SourceURL
		if c.Token.Signature != "" {
			q := url.Values{}
			q.Set("sig", c.Token.Signature)
			q.Set("token", c.Token.Value)
			signedURL += "?" + q.Encode()
		}
		h := 0
		fmt.Sscanf(vq.Quality, "%d", &h)
		info.Formats = append(info.Formats, model.Format{
			ID:       vq.Quality + "p",
			URL:      signedURL,
			Ext:      "mp4",
			VCodec:   "h264",
			ACodec:   "aac",
			Protocol: "https",
			Height:   h,
			FPS:      vq.FrameRate,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h + 150,
			Label:    vq.Quality + "p clip",
		})
	}
	return info, nil
}
