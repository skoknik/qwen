// Package douyutv — экстрактор Douyu TV douyu.com / v.douyu.com (1-to-1 аналог yt_dlp/extractor/douyutv.py).
package douyutv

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

func (e *Extractor) Name() string { return "douyutv" }

func (e *Extractor) Domains() []string {
	return []string{"douyu.com", "www.douyu.com", "v.douyu.com", "m.douyu.com"}
}

var reDouyuRoom = regexp.MustCompile(`/(?:show/)?([A-Za-z0-9]+)`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reDouyuRoom.MatchString(u.Path) && u.Path != "/"
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reDouyuRoom.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь ID Douyu из %s", u)
	}
	id := m[1]
	apiURL := "https://open.douyucdn.cn/api/RoomApi/room/" + id
	raw, err := opts.Client.GetContext(ctx, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Douyu RoomApi: %w", err)
	}
	return ParseRoomJSON(raw, id, u.String())
}

type douyuRoomResp struct {
	Error int `json:"error"`
	Data  struct {
		RoomID     string `json:"room_id"`
		RoomName   string `json:"room_name"`
		OwnerName  string `json:"owner_name"`
		RoomThumb  string `json:"room_thumb"`
		RoomStatus string `json:"room_status"`
		HLSURL     string `json:"hls_url"`
		RTMPURL    string `json:"rtmp_url"`
		RTMPLive   string `json:"rtmp_live"`
	} `json:"data"`
}

// ParseRoomJSON разбирает JSON Douyu RoomApi / live info.
func ParseRoomJSON(data []byte, id, pageURL string) (*model.VideoInfo, error) {
	var r douyuRoomResp
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("разбор JSON Douyu: %w", err)
	}
	if r.Error != 0 {
		return nil, fmt.Errorf("Douyu API вернул ошибку %d", r.Error)
	}
	d := r.Data
	if d.RoomID != "" {
		id = d.RoomID
	}
	info := &model.VideoInfo{
		ID:         id,
		Title:      d.RoomName,
		Uploader:   d.OwnerName,
		Thumbnail:  d.RoomThumb,
		IsLive:     d.RoomStatus == "1",
		URL:        pageURL,
		WebpageURL: pageURL,
		Extractor:  "douyutv",
	}
	if d.HLSURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:       "douyu-hls",
			URL:      d.HLSURL,
			Ext:      "mp4",
			Protocol: "m3u8",
			HasVideo: true,
			HasAudio: true,
			Quality:  11080,
		})
	}
	if d.RTMPURL != "" && d.RTMPLive != "" {
		full := strings.TrimRight(d.RTMPURL, "/") + "/" + strings.TrimLeft(d.RTMPLive, "/")
		info.Formats = append(info.Formats, model.Format{
			ID:       "douyu-flv",
			URL:      full,
			Ext:      "flv",
			Protocol: "https",
			HasVideo: true,
			HasAudio: true,
			Quality:  10720,
		})
	}
	if len(info.Formats) == 0 {
		return nil, fmt.Errorf("потоки Douyu %s не найдены", id)
	}
	return info, nil
}
