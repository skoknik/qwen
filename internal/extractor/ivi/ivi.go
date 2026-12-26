// Package ivi — экстрактор онлайн-кинотеатра Иви ivi.ru (1-to-1 аналог yt_dlp/extractor/ivi.py).
package ivi

import (
	"bytes"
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

func (e *Extractor) Name() string { return "ivi" }

func (e *Extractor) Domains() []string {
	return []string{"ivi.ru", "ivi.tv"}
}

var reIviID = regexp.MustCompile(`/watch/(?:[^/]+/)?(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reIviID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reIviID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID ivi.ru из %s", u)
	}
	id := m[1]
	numID, _ := strconv.Atoi(id)
	payload, _ := json.Marshal(map[string]any{
		"method": "da.content.get",
		"params": []any{numID, map[string]any{"site": "s183"}},
	})
	resp, err := opts.Client.PostJSON("https://api.ivi.ru/light/", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("API ivi.ru: %w", err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("ivi.ru HTTP %d", resp.StatusCode)
	}
	return ParseAPIResponse(buf.Bytes(), id, u.String())
}

type iviResp struct {
	Result struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Duration    int    `json:"duration"`
		Files       []struct {
			URL           string `json:"url"`
			ContentFormat string `json:"content_format"`
		} `json:"files"`
	} `json:"result"`
}

// ParseAPIResponse разбирает JSON-RPC ответ api.ivi.ru/light/.
func ParseAPIResponse(data []byte, fallbackID, pageURL string) (*model.VideoInfo, error) {
	var r iviResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON ivi.ru: %w", err)
	}
	id := fallbackID
	if r.Result.ID > 0 {
		id = strconv.Itoa(r.Result.ID)
	}
	info := &model.VideoInfo{
		ID:          id,
		Title:       r.Result.Title,
		Description: r.Result.Description,
		Duration:    float64(r.Result.Duration),
		URL:         pageURL,
		WebpageURL:  pageURL,
		Extractor:   "ivi",
	}
	for i, f := range r.Result.Files {
		if f.URL == "" {
			continue
		}
		proto := "https"
		if strings.Contains(f.URL, ".m3u8") || strings.Contains(strings.ToLower(f.ContentFormat), "hls") {
			proto = "m3u8"
		} else if strings.Contains(f.URL, ".mpd") || strings.Contains(strings.ToLower(f.ContentFormat), "dash") {
			proto = "dash"
		}
		h := 480
		if strings.Contains(f.ContentFormat, "1080") {
			h = 1080
		} else if strings.Contains(f.ContentFormat, "720") {
			h = 720
		}
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("ivi-%d-%s", i, f.ContentFormat),
			URL:      f.URL,
			Ext:      "mp4",
			Protocol: proto,
			Height:   h,
			HasVideo: true,
			HasAudio: true,
			Quality:  10000 + h,
			Label:    f.ContentFormat,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("форматы ivi.ru %s не найдены", id)
	}
	return info, nil
}
