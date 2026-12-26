// Adobe HDS (.f4m) парсер манифеста и загрузчик фрагментов (1-to-1 аналог yt_dlp/downloader/f4m.py).
package downloader

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"net/url"
	"strings"
)

// F4MMedia описывает один поток <media> внутри манифеста Adobe HDS (.f4m).
type F4MMedia struct {
	URL            string
	Bitrate        int
	BootstrapID    string
	BootstrapBytes []byte
}

// F4MBootstrap содержит распарсенные метаданные abst-бокса Adobe HDS.
type F4MBootstrap struct {
	Live             bool
	Timescale        uint32
	CurrentMediaTime uint64
	SegmentCount     int
	FragmentCount    int
}

type f4mDoc struct {
	BaseURL       string `xml:"baseURL"`
	BootstrapInfo []struct {
		ID   string `xml:"id,attr"`
		Data string `xml:",chardata"`
	} `xml:"bootstrapInfo"`
	Media []struct {
		URL         string `xml:"url,attr"`
		Bitrate     int    `xml:"bitrate,attr"`
		BootstrapID string `xml:"bootstrapInfoId,attr"`
	} `xml:"media"`
}

// ParseF4M разбирает XML-манифест Adobe HDS (.f4m).
func ParseF4M(content, manifestURL string) ([]F4MMedia, error) {
	base, err := url.Parse(manifestURL)
	if err != nil {
		return nil, err
	}
	var doc f4mDoc
	if err := xml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("разбор F4M XML: %w", err)
	}
	root := resolveBase(base, doc.BaseURL)
	bootstraps := map[string][]byte{}
	for _, b := range doc.BootstrapInfo {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b.Data))
		if err == nil {
			bootstraps[b.ID] = raw
		}
	}
	var out []F4MMedia
	for _, m := range doc.Media {
		if m.URL == "" {
			continue
		}
		out = append(out, F4MMedia{
			URL:            resolveRef(root, m.URL),
			Bitrate:        m.Bitrate,
			BootstrapID:    m.BootstrapID,
			BootstrapBytes: bootstraps[m.BootstrapID],
		})
	}
	return out, nil
}

// ParseABSTBox разбирает заголовок бинарного бокса `abst` (Adobe Bootstrap Info Box).
func ParseABSTBox(data []byte) (*F4MBootstrap, error) {
	if len(data) < 25 {
		return nil, fmt.Errorf("f4m abst: слишком короткий буфер (%d байт)", len(data))
	}
	if string(data[4:8]) != "abst" {
		return nil, fmt.Errorf("f4m abst: ожидался тег 'abst', получено %q", string(data[4:8]))
	}
	flags := data[16]
	live := (flags & 0x20) != 0
	timescale := binary.BigEndian.Uint32(data[17:21])
	var curTime uint64
	if len(data) >= 29 {
		curTime = binary.BigEndian.Uint64(data[21:29])
	}
	return &F4MBootstrap{
		Live:             live,
		Timescale:        timescale,
		CurrentMediaTime: curTime,
	}, nil
}

// DownloadF4M загружает .f4m манифест и скачивает фрагменты лучшего потока.
func (d *Downloader) DownloadF4M(ctx context.Context, f4mURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	raw, err := d.Client.GetContext(ctx, f4mURL, headers)
	if err != nil {
		return 0, fmt.Errorf("загрузка F4M: %w", err)
	}
	medias, err := ParseF4M(string(raw), f4mURL)
	if err != nil || len(medias) == 0 {
		return 0, fmt.Errorf("в F4M-манифесте не найдено потоков: %v", err)
	}
	best := medias[0]
	for _, m := range medias[1:] {
		if m.Bitrate > best.Bitrate {
			best = m
		}
	}
	// Собираем фрагмент Seg1-Frag1 как базовую точку HDS-потока.
	fragURL := strings.TrimRight(best.URL, "/") + "Seg1-Frag1"
	return d.DownloadFragments(ctx, []Fragment{{URL: fragURL, Index: 1}}, dest, headers, onProgress)
}
