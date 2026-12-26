// DASH (.mpd) парсер и загрузчик фрагментов (1-to-1 аналог yt_dlp/downloader/dash.py).
package downloader

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// DASHRepresentation описывает одно представление потока из MPD-манифеста.
type DASHRepresentation struct {
	ID        string
	MIMEType  string
	Codecs    string
	Bandwidth int64
	Width     int
	Height    int
	InitURL   string
	Segments  []string
}

type mpdDoc struct {
	BaseURL string      `xml:"BaseURL"`
	Periods []mpdPeriod `xml:"Period"`
}

type mpdPeriod struct {
	BaseURL        string             `xml:"BaseURL"`
	AdaptationSets []mpdAdaptationSet `xml:"AdaptationSet"`
}

type mpdAdaptationSet struct {
	MIMEType        string              `xml:"mimeType,attr"`
	Codecs          string              `xml:"codecs,attr"`
	BaseURL         string              `xml:"BaseURL"`
	SegmentTemplate *mpdSegmentTemplate `xml:"SegmentTemplate"`
	Representations []mpdRepresentation `xml:"Representation"`
}

type mpdRepresentation struct {
	ID              string              `xml:"id,attr"`
	MIMEType        string              `xml:"mimeType,attr"`
	Codecs          string              `xml:"codecs,attr"`
	Bandwidth       int64               `xml:"bandwidth,attr"`
	Width           int                 `xml:"width,attr"`
	Height          int                 `xml:"height,attr"`
	BaseURL         string              `xml:"BaseURL"`
	SegmentTemplate *mpdSegmentTemplate `xml:"SegmentTemplate"`
	SegmentList     *mpdSegmentList     `xml:"SegmentList"`
}

type mpdSegmentTemplate struct {
	Initialization  string              `xml:"initialization,attr"`
	Media           string              `xml:"media,attr"`
	StartNumber     int                 `xml:"startNumber,attr"`
	Timescale       int64               `xml:"timescale,attr"`
	Duration        int64               `xml:"duration,attr"`
	SegmentTimeline *mpdSegmentTimeline `xml:"SegmentTimeline"`
}

type mpdSegmentTimeline struct {
	Entries []mpdTimelineS `xml:"S"`
}

type mpdTimelineS struct {
	T int64 `xml:"t,attr"`
	D int64 `xml:"d,attr"`
	R int   `xml:"r,attr"`
}

type mpdSegmentList struct {
	Initialization *mpdInit       `xml:"Initialization"`
	SegmentURLs    []mpdSegmentUR `xml:"SegmentURL"`
}

type mpdInit struct {
	SourceURL string `xml:"sourceURL,attr"`
}

type mpdSegmentUR struct {
	Media string `xml:"media,attr"`
}

// ParseMPD разбирает XML-манифест MPEG-DASH (.mpd) и возвращает список представлений с сегментами.
func ParseMPD(content, manifestURL string) ([]DASHRepresentation, error) {
	base, err := url.Parse(manifestURL)
	if err != nil {
		return nil, err
	}
	var doc mpdDoc
	if err := xml.Unmarshal([]byte(content), &doc); err != nil {
		return nil, fmt.Errorf("разбор MPD XML: %w", err)
	}

	rootBase := resolveBase(base, doc.BaseURL)
	var out []DASHRepresentation

	for _, period := range doc.Periods {
		pBase := resolveBase(rootBase, period.BaseURL)
		for _, aset := range period.AdaptationSets {
			aBase := resolveBase(pBase, aset.BaseURL)
			for _, rep := range aset.Representations {
				rBase := resolveBase(aBase, rep.BaseURL)

				mime := rep.MIMEType
				if mime == "" {
					mime = aset.MIMEType
				}
				codecs := rep.Codecs
				if codecs == "" {
					codecs = aset.Codecs
				}

				dr := DASHRepresentation{
					ID:        rep.ID,
					MIMEType:  mime,
					Codecs:    codecs,
					Bandwidth: rep.Bandwidth,
					Width:     rep.Width,
					Height:    rep.Height,
				}

				tmpl := rep.SegmentTemplate
				if tmpl == nil {
					tmpl = aset.SegmentTemplate
				}

				switch {
				case tmpl != nil:
					if tmpl.Initialization != "" {
						initRef := expandDASHTemplate(tmpl.Initialization, rep.ID, 0, 0)
						dr.InitURL = resolveRef(rBase, initRef)
					}
					dr.Segments = buildTemplateSegments(rBase, tmpl, rep.ID)
				case rep.SegmentList != nil:
					if rep.SegmentList.Initialization != nil && rep.SegmentList.Initialization.SourceURL != "" {
						dr.InitURL = resolveRef(rBase, rep.SegmentList.Initialization.SourceURL)
					}
					for _, su := range rep.SegmentList.SegmentURLs {
						if su.Media != "" {
							dr.Segments = append(dr.Segments, resolveRef(rBase, su.Media))
						}
					}
				case rep.BaseURL != "":
					dr.Segments = []string{rBase.String()}
				}

				if len(dr.Segments) > 0 {
					out = append(out, dr)
				}
			}
		}
	}
	return out, nil
}

// DownloadDASH загружает MPD-манифест, выбирает лучшее видео-представление и скачивает его сегменты.
func (d *Downloader) DownloadDASH(ctx context.Context, mpdURL, dest string, headers map[string]string, onProgress ProgressFn) (int64, error) {
	raw, err := d.Client.GetContext(ctx, mpdURL, headers)
	if err != nil {
		return 0, fmt.Errorf("загрузка MPD: %w", err)
	}
	reps, err := ParseMPD(string(raw), mpdURL)
	if err != nil {
		return 0, err
	}
	if len(reps) == 0 {
		return 0, fmt.Errorf("в MPD не найдено представлений с сегментами")
	}
	best := reps[0]
	for _, r := range reps[1:] {
		if r.Height > best.Height || (r.Height == best.Height && r.Bandwidth > best.Bandwidth) {
			best = r
		}
	}

	frags := make([]Fragment, 0, len(best.Segments)+1)
	if best.InitURL != "" {
		frags = append(frags, Fragment{URL: best.InitURL, Index: 0})
	}
	for i, seg := range best.Segments {
		frags = append(frags, Fragment{URL: seg, Index: i + 1})
	}
	return d.DownloadFragments(ctx, frags, dest, headers, onProgress)
}

func buildTemplateSegments(base *url.URL, tmpl *mpdSegmentTemplate, repID string) []string {
	if tmpl.Media == "" {
		return nil
	}
	startNum := tmpl.StartNumber
	if startNum == 0 {
		startNum = 1
	}
	var segs []string
	if tmpl.SegmentTimeline != nil && len(tmpl.SegmentTimeline.Entries) > 0 {
		var curTime int64
		num := startNum
		for _, entry := range tmpl.SegmentTimeline.Entries {
			if entry.T > 0 {
				curTime = entry.T
			}
			repeat := entry.R
			if repeat < 0 {
				repeat = 0
			}
			for i := 0; i <= repeat; i++ {
				ref := expandDASHTemplate(tmpl.Media, repID, num, curTime)
				segs = append(segs, resolveRef(base, ref))
				curTime += entry.D
				num++
			}
		}
	}
	return segs
}

func expandDASHTemplate(pattern, repID string, number int, timestamp int64) string {
	s := strings.ReplaceAll(pattern, "$RepresentationID$", repID)
	s = strings.ReplaceAll(s, "$Number$", strconv.Itoa(number))
	s = strings.ReplaceAll(s, "$Time$", strconv.FormatInt(timestamp, 10))
	return s
}

func resolveBase(parent *url.URL, child string) *url.URL {
	child = strings.TrimSpace(child)
	if child == "" {
		return parent
	}
	u, err := url.Parse(child)
	if err != nil {
		return parent
	}
	return parent.ResolveReference(u)
}
