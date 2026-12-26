// Интеграция со SponsorBlock API (1-to-1 аналог yt_dlp/postprocessor/sponsorblock.py).
package postprocess

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// DefaultSponsorBlockAPI — публичный endpoint SponsorBlock.
const DefaultSponsorBlockAPI = "https://sponsor.ajay.app"

// DefaultSponsorBlockCategories — стандартные категории SponsorBlock из yt-dlp.
var DefaultSponsorBlockCategories = []string{
	"sponsor", "intro", "outro", "selfpromo", "preview", "filler", "interaction", "music_offtopic",
}

// SponsorBlockSegment — один сегмент из ответа /api/skipSegments.
type SponsorBlockSegment struct {
	Category   string     `json:"category"`
	ActionType string     `json:"actionType"`
	Segment    [2]float64 `json:"segment"`
	UUID       string     `json:"UUID"`
}

// SponsorBlockPP загружает спонсорские сегменты и добавляет их в VideoInfo.Chapters.
type SponsorBlockPP struct {
	Client     *utils.Client
	APIBase    string
	Categories []string
}

// NewSponsorBlockPP создаёт постобработчик SponsorBlock.
func NewSponsorBlockPP(c *utils.Client, categories []string) *SponsorBlockPP {
	cats := categories
	if len(cats) == 0 || (len(cats) == 1 && strings.EqualFold(cats[0], "all")) {
		cats = DefaultSponsorBlockCategories
	}
	return &SponsorBlockPP{
		Client:     c,
		APIBase:    DefaultSponsorBlockAPI,
		Categories: cats,
	}
}

// Name возвращает имя постобработчика.
func (s *SponsorBlockPP) Name() string { return "SponsorBlock" }

// FetchSegments запрашивает сегменты SponsorBlock по YouTube videoID.
func (s *SponsorBlockPP) FetchSegments(ctx context.Context, videoID string) ([]SponsorBlockSegment, error) {
	if videoID == "" {
		return nil, fmt.Errorf("пустой videoID для SponsorBlock")
	}
	base := strings.TrimRight(s.APIBase, "/")
	if base == "" {
		base = DefaultSponsorBlockAPI
	}
	q := url.Values{}
	q.Set("videoID", videoID)
	catsJSON, _ := json.Marshal(s.Categories)
	q.Set("categories", string(catsJSON))

	endpoint := base + "/api/skipSegments?" + q.Encode()
	raw, err := s.Client.GetContext(ctx, endpoint, nil)
	if err != nil {
		// 404 означает, что для видео нет сегментов SponsorBlock.
		if strings.Contains(err.Error(), "404") {
			return nil, nil
		}
		return nil, err
	}
	var segs []SponsorBlockSegment
	if err := json.Unmarshal(raw, &segs); err != nil {
		return nil, fmt.Errorf("разбор ответа SponsorBlock: %w", err)
	}
	return segs, nil
}

// SegmentsToChapters преобразует сегменты SponsorBlock в главы model.Chapter.
func SegmentsToChapters(segs []SponsorBlockSegment) []model.Chapter {
	chapters := make([]model.Chapter, 0, len(segs))
	for _, seg := range segs {
		if seg.Segment[1] <= seg.Segment[0] {
			continue
		}
		title := "[SponsorBlock]: " + sponsorCategoryTitle(seg.Category)
		chapters = append(chapters, model.Chapter{
			Title:     title,
			StartTime: seg.Segment[0],
			EndTime:   seg.Segment[1],
		})
	}
	return chapters
}

// Run загружает сегменты и дополняет info.Chapters (без изменения файла на диске).
func (s *SponsorBlockPP) Run(ctx context.Context, filePath string, info *model.VideoInfo) (string, []string, error) {
	if info == nil || info.ID == "" {
		return filePath, nil, nil
	}
	segs, err := s.FetchSegments(ctx, info.ID)
	if err != nil {
		return filePath, nil, err
	}
	if len(segs) > 0 {
		info.Chapters = append(info.Chapters, SegmentsToChapters(segs)...)
	}
	return filePath, nil, nil
}

func sponsorCategoryTitle(cat string) string {
	switch cat {
	case "sponsor":
		return "Sponsor"
	case "intro":
		return "Intermission/Intro Animation"
	case "outro":
		return "Endcards/Credits"
	case "selfpromo":
		return "Unpaid/Self Promotion"
	case "preview":
		return "Preview/Recap"
	case "interaction":
		return "Interaction Reminder"
	case "music_offtopic":
		return "Non-Music Section"
	case "filler":
		return "Filler Tangent"
	default:
		return cat
	}
}
