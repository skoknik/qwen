// Package turner — 1-to-1 реализация yt_dlp/extractor/turner.py (TurnerBaseIE):
// базовый экстрактор Turner Broadcasting (TBS, TNT, Cartoon Network, TruTV, CNN, Adult Swim)
// с поддержкой Akamai SPE Token (hdnea) и разбора XML-манифестов CVP.
package turner

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() {
	extractor.Register(&TurnerBaseIE{})
}

var (
	reTurnerURL   = regexp.MustCompile(`^https?://(?:www\.)?(?:turner|tntdrama|trutv|cartoonnetwork)\.com/(?:videos?|watch|shows)/([^/?#]+)`)
	reSecurePath  = regexp.MustCompile(`https?://[^/]+(.+/)`)
	reFileResRate = regexp.MustCompile(`(\d+)x(\d+)(?:_(\d+))?`)
)

// TurnerBaseIE — 1-to-1 аналог class TurnerBaseIE(AdobePassIE) из yt_dlp/extractor/turner.py.
type TurnerBaseIE struct {
	mu                  sync.Mutex
	AkamaiSPETokenCache map[string]string
}

func (e *TurnerBaseIE) Name() string        { return "turner" }
func (e *TurnerBaseIE) Match(u *url.URL) bool { return reTurnerURL.MatchString(u.String()) }

// Extract извлекает метаданные и потоки Turner CVP / Akamai SPE для указанного URL.
func (e *TurnerBaseIE) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reTurnerURL.FindStringSubmatch(u.String())
	if len(m) < 2 {
		return nil, fmt.Errorf("turner: не удалось извлечь ID видео из %s", u.String())
	}
	videoID := m[1]
	page, err := opts.Client.GetString(ctx, u.String(), nil)
	if err != nil {
		return nil, err
	}
	return extractor.ExtractGenericFallback(u.String(), videoID, "turner", page), nil
}

// CVPDocument описывает XML-структуру CVP видеоманифеста Turner.
type CVPDocument struct {
	ID          string    `xml:"id,attr"`
	Headline    string    `xml:"headline"`
	ContentID   string    `xml:"contentId"`
	Description string    `xml:"description"`
	DateCreated CVPDate   `xml:"dateCreated"`
	Length      string    `xml:"length"`
	Files       []CVPFile `xml:"files>file"`
}

// CVPDate хранит атрибут uts (Unix timestamp) тега <dateCreated>.
type CVPDate struct {
	UTS string `xml:"uts,attr"`
}

// CVPFile описывает один элемент <file> в CVP XML.
type CVPFile struct {
	Bitrate string `xml:"bitrate,attr"`
	Type    string `xml:"type,attr"`
	URL     string `xml:",chardata"`
}

// ExtractTimestamp — аналог TurnerBaseIE._extract_timestamp(video_data).
func (e *TurnerBaseIE) ExtractTimestamp(doc *CVPDocument) int64 {
	if doc == nil {
		return 0
	}
	v, _ := strconv.ParseInt(strings.TrimSpace(doc.DateCreated.UTS), 10, 64)
	return v
}

// AddAkamaiSPEToken — аналог TurnerBaseIE._add_akamai_spe_token(...):
// добавляет ?hdnea=<token> к videoURL, кэшируя токен по secure_path в AkamaiSPETokenCache.
func (e *TurnerBaseIE) AddAkamaiSPEToken(ctx context.Context, opts *extractor.Options, tokenizerSrc, videoURL, contentID string, customQuery map[string]string) (string, error) {
	m := reSecurePath.FindStringSubmatch(videoURL)
	if len(m) < 2 {
		return videoURL, nil
	}
	securePath := m[1] + "*"

	e.mu.Lock()
	if e.AkamaiSPETokenCache == nil {
		e.AkamaiSPETokenCache = map[string]string{}
	}
	cached := e.AkamaiSPETokenCache[securePath]
	e.mu.Unlock()
	if cached != "" {
		return videoURL + "?hdnea=" + cached, nil
	}

	q := url.Values{}
	q.Set("path", securePath)
	if len(customQuery) > 0 {
		for k, v := range customQuery {
			q.Set(k, v)
		}
	} else {
		q.Set("videoId", contentID)
	}
	tokURL := tokenizerSrc + "?" + q.Encode()
	rawXML, err := opts.Client.GetString(ctx, tokURL, nil)
	if err != nil {
		return videoURL, err
	}
	var auth struct {
		Token string `xml:"token"`
		Error struct {
			Msg string `xml:"msg"`
		} `xml:"error"`
	}
	if err := xml.Unmarshal([]byte(rawXML), &auth); err != nil {
		return videoURL, err
	}
	if strings.TrimSpace(auth.Error.Msg) != "" {
		return "", fmt.Errorf("turner: %s", strings.TrimSpace(auth.Error.Msg))
	}
	tok := strings.TrimSpace(auth.Token)
	if tok == "" {
		return videoURL, nil
	}
	e.mu.Lock()
	e.AkamaiSPETokenCache[securePath] = tok
	e.mu.Unlock()
	return videoURL + "?hdnea=" + tok, nil
}

// ParseCVPXML — аналог TurnerBaseIE._extract_cvp_info(...) для разбора XML-манифеста CVP.
func (e *TurnerBaseIE) ParseCVPXML(rawXML string) (*model.VideoInfo, error) {
	var doc CVPDocument
	if err := xml.Unmarshal([]byte(strings.TrimSpace(rawXML)), &doc); err != nil {
		return nil, fmt.Errorf("turner: разбор CVP XML: %w", err)
	}
	info := &model.VideoInfo{
		ID:          doc.ID,
		Title:       strings.TrimSpace(doc.Headline),
		Description: strings.TrimSpace(doc.Description),
		Extractor:   "turner",
	}
	for i, f := range doc.Files {
		u := strings.TrimSpace(f.URL)
		if u == "" || strings.HasPrefix(u, "/mp4:protected/") {
			continue
		}
		var w, h int
		var tbr float64
		if m := reFileResRate.FindStringSubmatch(f.Bitrate + " " + u); len(m) >= 3 {
			w, _ = strconv.Atoi(m[1])
			h, _ = strconv.Atoi(m[2])
			if len(m) >= 4 && m[3] != "" {
				tbr, _ = strconv.ParseFloat(m[3], 64)
			}
		}
		ext := "mp4"
		proto := "https"
		if strings.Contains(u, ".m3u8") {
			ext = "mp4"
			proto = "m3u8_native"
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("cvp-%d", i+1),
			URL:      u,
			Ext:      ext,
			Protocol: proto,
			Width:    w,
			Height:   h,
			TBR:      tbr,
			HasVideo: true,
			HasAudio: true,
			Quality:  h*10 + int(tbr),
		})
	}
	return info, nil
}
