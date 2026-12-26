package youtube

import (
	"strconv"
	"strings"

	"github.com/godl/godl/internal/model"
	"github.com/godl/godl/internal/utils"
)

// ParsePlayerResponse разбирает JSON ytInitialPlayerResponse (одинаковый формат
// для HTML-страницы и InnerTube API) в model.VideoInfo, включая субтитры и signatureCipher.
func ParsePlayerResponse(jsonData []byte) (*model.VideoInfo, error) {
	var pr playerResponse
	if err := utils.MustUnmarshal(jsonData, &pr); err != nil {
		return nil, err
	}
	if st := pr.PlayabilityStatus.Status; st != "" && st != "OK" {
		return nil, newPlayabilityError(st, pr.PlayabilityStatus.Reason)
	}

	thumb := pr.Microformat.PlayerMicroformatRenderer.Thumbnail.URL
	if thumb == "" && len(pr.VideoDetails.Thumbnail.Thumbnails) > 0 {
		last := pr.VideoDetails.Thumbnail.Thumbnails[len(pr.VideoDetails.Thumbnail.Thumbnails)-1]
		thumb = last.URL
	}

	uploadDate := strings.ReplaceAll(pr.Microformat.PlayerMicroformatRenderer.PublishDate, "-", "")
	if len(uploadDate) > 8 {
		uploadDate = uploadDate[:8]
	}

	info := &model.VideoInfo{
		ID:          pr.VideoDetails.VideoID,
		Title:       pr.VideoDetails.Title,
		URL:         "https://www.youtube.com/watch?v=" + pr.VideoDetails.VideoID,
		WebpageURL:  "https://www.youtube.com/watch?v=" + pr.VideoDetails.VideoID,
		Extractor:   "youtube",
		Duration:    float64(utils.AtoiDefault(pr.VideoDetails.LengthSeconds, 0)),
		Uploader:    pr.VideoDetails.Author,
		UploaderID:  pr.VideoDetails.ChannelID,
		UploadDate:  uploadDate,
		ViewCount:   utils.ParseInt64(pr.VideoDetails.ViewCount),
		IsLive:      pr.VideoDetails.IsLiveContent,
		Description: pr.VideoDetails.ShortDescription,
		Thumbnail:   thumb,
	}

	for _, rf := range pr.StreamingData.Formats {
		info.Formats = append(info.Formats, convert(rf, false))
	}
	for _, rf := range pr.StreamingData.AdaptiveFormats {
		info.Formats = append(info.Formats, convert(rf, true))
	}
	if pr.StreamingData.HLSManifestURL != "" {
		info.Formats = append(info.Formats, model.Format{
			ID:          "hls",
			URL:         pr.StreamingData.HLSManifestURL,
			ManifestURL: pr.StreamingData.HLSManifestURL,
			Ext:         "mp4",
			Protocol:    "m3u8",
			HasVideo:    true,
			HasAudio:    true,
			Quality:     10500,
			Label:       "HLS manifest",
		})
	}

	for _, ct := range pr.Captions.PlayerCaptionsTracklistRenderer.CaptionTracks {
		if ct.BaseURL == "" || ct.LanguageCode == "" {
			continue
		}
		subURL := ct.BaseURL
		if !strings.Contains(subURL, "fmt=") {
			sep := "&"
			if !strings.Contains(subURL, "?") {
				sep = "?"
			}
			subURL += sep + "fmt=vtt"
		}
		info.Subtitles = append(info.Subtitles, model.Subtitle{
			Lang: ct.LanguageCode,
			Name: ct.Name.SimpleText,
			URL:  subURL,
			Ext:  "vtt",
			Auto: ct.Kind == "asr",
		})
	}

	return info, nil
}

// NeedsDecipher проверяет, есть ли форматы без прямого URL, требующие расшифровки signatureCipher.
func NeedsDecipher(info *model.VideoInfo) bool {
	for i := range info.Formats {
		f := info.Formats[i]
		if f.URL == "" && f.SignatureCipher != "" {
			return true
		}
	}
	return false
}

func extFromMime(mime string, hasVideo bool) string {
	switch {
	case strings.Contains(mime, "audio/mp4"):
		return "m4a"
	case strings.Contains(mime, "mp4"):
		return "mp4"
	case strings.Contains(mime, "webm"):
		return "webm"
	case !hasVideo:
		return "m4a"
	default:
		return "mp4"
	}
}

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
	cipher := rf.SignatureCipher
	if cipher == "" {
		cipher = rf.Cipher
	}
	f := model.Format{
		ID:              strconv.Itoa(rf.Itag),
		URL:             rf.URL,
		SignatureCipher: cipher,
		Ext:             extFromMime(rf.MimeType, isVideo),
		MIMEType:        rf.MimeType,
		VCodec:          vcodec,
		ACodec:          acodec,
		Protocol:        "https",
		Width:           rf.Width,
		Height:          rf.Height,
		FPS:             rf.Fps,
		ASR:             utils.AtoiDefault(rf.AudioSampleRate, 0),
		Filesize:        utils.ParseInt64(rf.ContentLength),
		TBR:             float64(rf.Bitrate) / 1000,
		HasVideo:        isVideo,
		HasAudio:        hasAudio,
		IsAdaptive:      adaptive,
	}
	f.Quality = qualityScore(f)
	f.Label = formatLabel(f)
	return f
}
