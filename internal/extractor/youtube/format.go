package youtube

import (
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// ParsePlayerResponse разбирает JSON ytInitialPlayerResponse (одинаковый формат
// для HTML-страницы и InnerTube API) в VideoInfo.
func ParsePlayerResponse(jsonData []byte) (*model.VideoInfo, error) {
	var pr playerResponse
	if err := utils.MustUnmarshal(jsonData, &pr); err != nil {
		return nil, err
	}
	if st := pr.PlayabilityStatus.Status; st != "" && st != "OK" {
		return nil, newPlayabilityError(st, pr.PlayabilityStatus.Reason)
	}
	info := &model.VideoInfo{
		ID:          pr.VideoDetails.VideoID,
		Title:       pr.VideoDetails.Title,
		URL:         "https://www.youtube.com/watch?v=" + pr.VideoDetails.VideoID,
		Extractor:   "youtube",
		Duration:    float64(utils.AtoiDefault(pr.VideoDetails.LengthSeconds, 0)),
		Uploader:    pr.VideoDetails.Author,
		ViewCount:   utils.ParseInt64(pr.VideoDetails.ViewCount),
		Description: pr.VideoDetails.ShortDescription,
		Thumbnail:   pr.Microformat.PlayerMicroformatRenderer.Thumbnail.URL,
	}
	for _, rf := range pr.StreamingData.Formats {
		info.Formats = append(info.Formats, convert(rf, false))
	}
	for _, rf := range pr.StreamingData.AdaptiveFormats {
		info.Formats = append(info.Formats, convert(rf, true))
	}
	return info, nil
}

// NeedsDecipher — есть ли форматы с подписанными/обфусцированными URL.
func NeedsDecipher(info *model.VideoInfo) bool {
	for i := range info.Formats {
		f := info.Formats[i]
		if f.URL == "" {
			continue
		}
		if strings.Contains(f.URL, "signature=") || strings.Contains(f.URL, "s=") ||
			strings.Contains(f.URL, "/s/") || strings.Contains(f.URL, "n=") {
			return true
		}
	}
	return false
}

func extFromMime(mime string) string {
	switch {
	case strings.Contains(mime, "mp4"):
		return "mp4"
	case strings.Contains(mime, "webm"):
		return "webm"
	default:
		return "mp4"
	}
}

// convert конвертирует rawFormat из playerResponse в model.Format
// (аналог _extract_formats + форматных полей YoutubeIE).
func convert(rf rawFormat, adaptive bool) model.Format {
	codecs := codecsFromMime(rf.MimeType)
	isVideo := rf.Height > 0 || strings.HasPrefix(codecs, "av01") ||
		strings.HasPrefix(codecs, "vp") || strings.HasPrefix(codecs, "avc")
	hasAudio := strings.Contains(codecs, "mp4a") || strings.Contains(codecs, "opus") ||
		strings.Contains(codecs, "aac") || !isVideo
	if rf.HasVideo != nil {
		isVideo = *rf.HasVideo
	}
	if rf.HasAudio != nil {
		hasAudio = *rf.HasAudio
	}
	vcodec, acodec := "none", "none"
	if isVideo {
		vcodec = firstCodec(codecs)
	}
	if hasAudio {
		acodec = audioCodec(codecs)
	}
	f := model.Format{
		ID: strconv.Itoa(rf.Itag), URL: rf.URL, Ext: extFromMime(rf.MimeType),
		MIMEType: rf.MimeType, VCodec: vcodec, ACodec: acodec, Protocol: "https",
		Width: rf.Width, Height: rf.Height, FPS: rf.Fps,
		Filesize: utils.ParseInt64(rf.ContentLength), TBR: float64(rf.Bitrate) / 1000,
		HasVideo: isVideo, HasAudio: hasAudio, IsAdaptive: adaptive,
	}
	f.Quality = qualityScore(f)
	f.Label = formatLabel(f)
	return f
}
