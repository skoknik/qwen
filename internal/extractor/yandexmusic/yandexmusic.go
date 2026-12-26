// Package yandexmusic — экстрактор Яндекс.Музыка music.yandex.ru (1-to-1 аналог yt_dlp/extractor/yandexmusic.py).
package yandexmusic

import (
	"context"
	"crypto/md5"
	"encoding/hex"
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

func (e *Extractor) Name() string { return "yandexmusic" }

func (e *Extractor) Domains() []string {
	return []string{"music.yandex.ru", "music.yandex.com", "music.yandex.by", "music.yandex.kz"}
}

var reYandexTrack = regexp.MustCompile(`/album/(\d+)/track/(\d+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reYandexTrack.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reYandexTrack.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID трека Яндекс.Музыки из %s", u)
	}
	albumID, trackID := m[1], m[2]
	apiURL := "https://music.yandex.ru/handlers/track.jsx?track=" + trackID + ":" + albumID
	raw, err := opts.Client.GetContext(ctx, apiURL, map[string]string{"Referer": "https://music.yandex.ru/"})
	if err != nil {
		return nil, fmt.Errorf("YandexMusic track API: %w", err)
	}
	return ParseTrackJSON(raw, trackID, u.String())
}

// BuildDownloadURL собирает подписанный URL скачивания аудиофайла Яндекс.Музыки (алгоритм XGRlBW9FXlekgbPrRHuSiA).
func BuildDownloadURL(host, path, ts, s string) string {
	cleanPath := strings.TrimPrefix(path, "/")
	sum := md5.Sum([]byte("XGRlBW9FXlekgbPrRHuSiA" + cleanPath + s))
	sign := hex.EncodeToString(sum[:])
	return fmt.Sprintf("https://%s/get-mp3/%s/%s/%s", host, sign, ts, cleanPath)
}

type yandexTrackResp struct {
	Track struct {
		ID         string `json:"id"`
		Title      string `json:"title"`
		DurationMs int    `json:"durationMs"`
		CoverURI   string `json:"coverUri"`
		Artists    []struct {
			Name string `json:"name"`
		} `json:"artists"`
		Albums []struct {
			Title string `json:"title"`
		} `json:"albums"`
		DownloadInfo struct {
			Host    string `json:"host"`
			Path    string `json:"path"`
			TS      string `json:"ts"`
			S       string `json:"s"`
			Codec   string `json:"codec"`
			Bitrate int    `json:"bitrateInKbps"`
		} `json:"downloadInfo"`
	} `json:"track"`
}

// ParseTrackJSON разбирает JSON handlers/track.jsx.
func ParseTrackJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r yandexTrackResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON YandexMusic: %w", err)
	}
	tr := r.Track
	artist := ""
	if len(tr.Artists) > 0 {
		artist = tr.Artists[0].Name
	}
	album := ""
	if len(tr.Albums) > 0 {
		album = tr.Albums[0].Title
	}
	thumb := ""
	if tr.CoverURI != "" {
		thumb = "https://" + strings.ReplaceAll(tr.CoverURI, "%%", "400x400")
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      tr.Title,
		Uploader:   artist,
		Artist:     artist,
		Track:      tr.Title,
		Album:      album,
		Duration:   float64(tr.DurationMs) / 1000,
		Thumbnail:  thumb,
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "yandexmusic",
	}
	di := tr.DownloadInfo
	if di.Host != "" && di.Path != "" {
		ext := di.Codec
		if ext == "" {
			ext = "mp3"
		}
		dlURL := BuildDownloadURL(di.Host, di.Path, di.TS, di.S)
		info.Formats = append(info.Formats, model.Format{
			ID:       fmt.Sprintf("%s-%d", ext, di.Bitrate),
			URL:      dlURL,
			Ext:      ext,
			Protocol: "https",
			ABR:      float64(di.Bitrate),
			HasVideo: false,
			HasAudio: true,
			Quality:  di.Bitrate,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("аудиопотоки Яндекс.Музыки %s не найдены", id)
	}
	return info, nil
}
