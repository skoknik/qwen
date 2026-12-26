// Package soundcloud — экстрактор SoundCloud (аналог yt_dlp/extractor/soundcloud.py).
package soundcloud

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

func (e *Extractor) Name() string      { return "soundcloud" }
func (e *Extractor) Domains() []string { return []string{"soundcloud.com", "m.soundcloud.com"} }

func (e *Extractor) Accept(u *url.URL) bool {
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	return len(parts) >= 2 && parts[0] != "discover" && parts[0] != "stream"
}

var (
	reHydration = regexp.MustCompile(`window\.__sc_hydration\s*=\s*(\[[\s\S]*?\]);`)
	reClientID  = regexp.MustCompile(`client_id["']?\s*[:=]\s*["']([A-Za-z0-9]{20,40})["']`)
)

type hydrationEntry struct {
	Hydratable string          `json:"hydratable"`
	Data       json.RawMessage `json:"data"`
}

type soundData struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Duration     int64  `json:"duration"` // миллисекунды
	ArtworkURL   string `json:"artwork_url"`
	PermalinkURL string `json:"permalink_url"`
	User         struct {
		Username string `json:"username"`
	} `json:"user"`
	Media struct {
		Transcodings []struct {
			URL    string `json:"url"`
			Preset string `json:"preset"`
			Format struct {
				Protocol string `json:"protocol"`
				MimeType string `json:"mime_type"`
			} `json:"format"`
		} `json:"transcodings"`
	} `json:"media"`
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	htmlBytes, err := opts.Client.GetContext(ctx, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("загрузка страницы SoundCloud: %w", err)
	}
	html := string(htmlBytes)
	info, transcodings, err := ParseHydration(html, u.String())
	if err != nil {
		return nil, err
	}

	clientID := ""
	if m := reClientID.FindStringSubmatch(html); m != nil {
		clientID = m[1]
	}

	for _, tc := range transcodings {
		streamEndpoint := tc.URL
		if clientID != "" {
			sep := "?"
			if strings.Contains(streamEndpoint, "?") {
				sep = "&"
			}
			streamEndpoint += sep + "client_id=" + url.QueryEscape(clientID)
		}
		raw, err := opts.Client.GetContext(ctx, streamEndpoint, nil)
		if err != nil {
			continue
		}
		var resolved struct {
			URL string `json:"url"`
		}
		if json.Unmarshal(raw, &resolved) != nil || resolved.URL == "" {
			continue
		}
		proto := "https"
		if tc.Protocol == "hls" {
			proto = "m3u8"
		}
		ext := "mp3"
		acodec := "mp3"
		if strings.Contains(tc.MimeType, "ogg") || strings.Contains(tc.Preset, "opus") {
			ext = "opus"
			acodec = "opus"
		}
		q := 500
		if proto == "https" {
			q += 100
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       tc.Preset,
			URL:      resolved.URL,
			Ext:      ext,
			MIMEType: tc.MimeType,
			VCodec:   "none",
			ACodec:   acodec,
			Protocol: proto,
			HasVideo: false,
			HasAudio: true,
			Quality:  q,
			Label:    "audio " + tc.Preset + " (" + proto + ")",
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("не удалось разрешить аудиопотоки SoundCloud (требуется актуальный client_id)")
	}
	return info, nil
}

type transcodingRef struct {
	URL      string
	Preset   string
	Protocol string
	MimeType string
}

// ParseHydration извлекает метаданные трека и список транскодингов из window.__sc_hydration.
func ParseHydration(html, pageURL string) (*model.VideoInfo, []transcodingRef, error) {
	m := reHydration.FindStringSubmatch(html)
	if m == nil {
		return nil, nil, fmt.Errorf("window.__sc_hydration не найден на странице SoundCloud")
	}
	var entries []hydrationEntry
	if err := json.Unmarshal([]byte(m[1]), &entries); err != nil {
		return nil, nil, fmt.Errorf("разбор __sc_hydration: %w", err)
	}
	for _, en := range entries {
		if en.Hydratable != "sound" {
			continue
		}
		var sd soundData
		if err := json.Unmarshal(en.Data, &sd); err != nil {
			return nil, nil, err
		}
		info := &model.VideoInfo{
			ID:         strconv.FormatInt(sd.ID, 10),
			Title:      sd.Title,
			URL:        pageURL,
			WebpageURL: sd.PermalinkURL,
			Extractor:  "soundcloud",
			Duration:   float64(sd.Duration) / 1000.0,
			Uploader:   sd.User.Username,
			Thumbnail:  sd.ArtworkURL,
		}
		var refs []transcodingRef
		for _, tc := range sd.Media.Transcodings {
			refs = append(refs, transcodingRef{
				URL:      tc.URL,
				Preset:   tc.Preset,
				Protocol: tc.Format.Protocol,
				MimeType: tc.Format.MimeType,
			})
		}
		return info, refs, nil
	}
	return nil, nil, fmt.Errorf("объект sound не найден в __sc_hydration")
}
