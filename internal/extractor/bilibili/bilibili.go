// Package bilibili — экстрактор Bilibili (1-to-1 аналог yt_dlp/extractor/bilibili.py).
package bilibili

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() { extractor.Register(&Extractor{}) }

type Extractor struct{}

func (e *Extractor) Name() string { return "bilibili" }

func (e *Extractor) Domains() []string {
	return []string{"bilibili.com", "b23.tv"}
}

var reBVID = regexp.MustCompile(`/video/(BV[0-9A-Za-z]{10})`)

func (e *Extractor) Accept(u *url.URL) bool {
	return reBVID.MatchString(u.Path)
}

func (e *Extractor) Extract(ctx context.Context, u *url.URL, opts *extractor.Options) (*model.VideoInfo, error) {
	m := reBVID.FindStringSubmatch(u.Path)
	if m == nil {
		return nil, fmt.Errorf("не удалось извлечь BV ID из %s", u)
	}
	bvid := m[1]
	hdrs := map[string]string{"Referer": "https://www.bilibili.com/video/" + bvid}

	viewRaw, err := opts.Client.GetContext(ctx, "https://api.bilibili.com/x/web-interface/view?bvid="+bvid, hdrs)
	if err != nil {
		return nil, fmt.Errorf("bilibili view API: %w", err)
	}
	info, cid, err := ParseView(viewRaw, bvid)
	if err != nil {
		return nil, err
	}

	playURL := fmt.Sprintf("https://api.bilibili.com/x/player/playurl?bvid=%s&cid=%d&qn=80&fnval=16", bvid, cid)
	playRaw, err := opts.Client.GetContext(ctx, playURL, hdrs)
	if err != nil {
		return nil, fmt.Errorf("bilibili playurl API: %w", err)
	}
	if err := ParsePlayURL(playRaw, info, hdrs); err != nil {
		return nil, err
	}
	return info, nil
}

type viewResp struct {
	Code int `json:"code"`
	Data struct {
		BVID     string  `json:"bvid"`
		CID      int64   `json:"cid"`
		Title    string  `json:"title"`
		Desc     string  `json:"desc"`
		Pic      string  `json:"pic"`
		Duration float64 `json:"duration"`
		Owner    struct {
			Name string `json:"name"`
		} `json:"owner"`
		Stat struct {
			View int64 `json:"view"`
			Like int64 `json:"like"`
		} `json:"stat"`
	} `json:"data"`
}

// ParseView разбирает ответ /x/web-interface/view и возвращает метаданные + cid.
func ParseView(data []byte, fallbackBVID string) (*model.VideoInfo, int64, error) {
	var vr viewResp
	if err := json.Unmarshal(data, &vr); err != nil {
		return nil, 0, fmt.Errorf("разбор Bilibili view: %w", err)
	}
	if vr.Code != 0 {
		return nil, 0, fmt.Errorf("bilibili API вернул код %d", vr.Code)
	}
	bvid := vr.Data.BVID
	if bvid == "" {
		bvid = fallbackBVID
	}
	info := &model.VideoInfo{
		ID:          bvid,
		Title:       vr.Data.Title,
		Description: vr.Data.Desc,
		Thumbnail:   vr.Data.Pic,
		Duration:    vr.Data.Duration,
		Uploader:    vr.Data.Owner.Name,
		ViewCount:   vr.Data.Stat.View,
		LikeCount:   vr.Data.Stat.Like,
		URL:         "https://www.bilibili.com/video/" + bvid,
		WebpageURL:  "https://www.bilibili.com/video/" + bvid,
		Extractor:   "bilibili",
	}
	return info, vr.Data.CID, nil
}

type playResp struct {
	Code int `json:"code"`
	Data struct {
		DURL []struct {
			URL  string `json:"url"`
			Size int64  `json:"size"`
		} `json:"durl"`
		Dash struct {
			Video []struct {
				ID        int    `json:"id"`
				BaseURL   string `json:"baseUrl"`
				Bandwidth int64  `json:"bandwidth"`
				Width     int    `json:"width"`
				Height    int    `json:"height"`
				Codecs    string `json:"codecs"`
			} `json:"video"`
			Audio []struct {
				ID        int    `json:"id"`
				BaseURL   string `json:"baseUrl"`
				Bandwidth int64  `json:"bandwidth"`
				Codecs    string `json:"codecs"`
			} `json:"audio"`
		} `json:"dash"`
	} `json:"data"`
}

// ParsePlayURL добавляет DASH/progressive форматы Bilibili в VideoInfo.
func ParsePlayURL(data []byte, info *model.VideoInfo, hdrs map[string]string) error {
	var pr playResp
	if err := json.Unmarshal(data, &pr); err != nil {
		return fmt.Errorf("разбор Bilibili playurl: %w", err)
	}
	for _, v := range pr.Data.Dash.Video {
		if v.BaseURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:          "dash-v-" + strconv.Itoa(v.ID),
			URL:         v.BaseURL,
			Ext:         "mp4",
			VCodec:      v.Codecs,
			ACodec:      "none",
			Protocol:    "https",
			Width:       v.Width,
			Height:      v.Height,
			TBR:         float64(v.Bandwidth) / 1000.0,
			HasVideo:    true,
			HasAudio:    false,
			IsAdaptive:  true,
			Quality:     10000 + v.Height,
			HTTPHeaders: hdrs,
		})
	}
	for _, a := range pr.Data.Dash.Audio {
		if a.BaseURL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:          "dash-a-" + strconv.Itoa(a.ID),
			URL:         a.BaseURL,
			Ext:         "m4a",
			VCodec:      "none",
			ACodec:      a.Codecs,
			Protocol:    "https",
			TBR:         float64(a.Bandwidth) / 1000.0,
			HasVideo:    false,
			HasAudio:    true,
			IsAdaptive:  true,
			Quality:     int(a.Bandwidth / 1000),
			HTTPHeaders: hdrs,
		})
	}
	for i, d := range pr.Data.DURL {
		if d.URL == "" {
			continue
		}
		info.Formats = append(info.Formats, model.Format{
			ID:          fmt.Sprintf("durl-%d", i),
			URL:         d.URL,
			Ext:         "mp4",
			Protocol:    "https",
			Filesize:    d.Size,
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10720,
			HTTPHeaders: hdrs,
		})
	}
	if len(info.Formats) == 0 {
		return fmt.Errorf("форматы Bilibili не найдены")
	}
	return nil
}
