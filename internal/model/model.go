// Package model — базовые типы godl (аналог info_dict из yt-dlp).
package model

// Format — один доступный формат (поток) видео/аудио.
type Format struct {
	ID              string            `json:"format_id"`
	URL             string            `json:"url"`
	ManifestURL     string            `json:"manifest_url,omitempty"`
	SignatureCipher string            `json:"-"`
	Ext             string            `json:"ext"`
	MIMEType        string            `json:"mime_type,omitempty"`
	VCodec          string            `json:"vcodec,omitempty"`
	ACodec          string            `json:"acodec,omitempty"`
	Protocol        string            `json:"protocol,omitempty"`
	Width           int               `json:"width,omitempty"`
	Height          int               `json:"height,omitempty"`
	FPS             float64           `json:"fps,omitempty"`
	ASR             int               `json:"asr,omitempty"`      // частота дискретизации аудио (Hz)
	Filesize        int64             `json:"filesize,omitempty"` // точный или оценочный размер в байтах
	TBR             float64           `json:"tbr,omitempty"`      // общий битрейт, kbit/s
	VBR             float64           `json:"vbr,omitempty"`      // битрейт видео, kbit/s
	ABR             float64           `json:"abr,omitempty"`      // битрейт аудио, kbit/s
	Language        string            `json:"language,omitempty"`
	Quality         int               `json:"quality"` // эвристика приоритета (yt-dlp style)
	HasVideo        bool              `json:"has_video"`
	HasAudio        bool              `json:"has_audio"`
	IsAdaptive      bool              `json:"is_adaptive,omitempty"`
	Label           string            `json:"label,omitempty"`
	HTTPHeaders     map[string]string `json:"http_headers,omitempty"`
}

// Resolution возвращает строку разрешения формата (например "1920x1080" или "audio only").
func (f Format) Resolution() string {
	if !f.HasVideo {
		return "audio only"
	}
	if f.Width > 0 && f.Height > 0 {
		return itoa(f.Width) + "x" + itoa(f.Height)
	}
	if f.Height > 0 {
		return itoa(f.Height) + "p"
	}
	return "unknown"
}

// Subtitle — дорожка субтитров.
type Subtitle struct {
	Lang string `json:"lang"`
	Name string `json:"name,omitempty"`
	URL  string `json:"url"`
	Ext  string `json:"ext"`
	Auto bool   `json:"auto,omitempty"`
}

// Chapter — глава внутри видео.
type Chapter struct {
	Title     string  `json:"title"`
	StartTime float64 `json:"start_time"`
	EndTime   float64 `json:"end_time"`
}

// VideoInfo — результат работы экстрактора (аналог info_dict из yt-dlp).
type VideoInfo struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"webpage_url,omitempty"`
	Extractor   string     `json:"extractor"`
	Duration    float64    `json:"duration,omitempty"`
	Uploader    string     `json:"uploader,omitempty"`
	UploaderID  string     `json:"uploader_id,omitempty"`
	UploadDate  string     `json:"upload_date,omitempty"` // YYYYMMDD
	ViewCount   int64      `json:"view_count,omitempty"`
	LikeCount   int64      `json:"like_count,omitempty"`
	AgeLimit    int        `json:"age_limit,omitempty"`
	IsLive      bool       `json:"is_live,omitempty"`
	Thumbnail   string     `json:"thumbnail,omitempty"`
	Description string     `json:"description,omitempty"`
	Series      string     `json:"series,omitempty"`
	Artist      string     `json:"artist,omitempty"`
	Track       string     `json:"track,omitempty"`
	Album       string     `json:"album,omitempty"`
	Formats     []Format   `json:"formats"`
	Subtitles   []Subtitle `json:"subtitles,omitempty"`
	Chapters    []Chapter  `json:"chapters,omitempty"`

	// Поля плейлиста:
	Entries       []*VideoInfo `json:"entries,omitempty"`
	Playlist      string       `json:"playlist_title,omitempty"`
	PlaylistID    string       `json:"playlist_id,omitempty"`
	PlaylistIndex int          `json:"playlist_index,omitempty"`
	PlaylistCount int          `json:"playlist_count,omitempty"`
	Requested     bool         `json:"-"`

	WebpageURL     string         `json:"webpage_url_full,omitempty"`
	AdditionalData map[string]any `json:"additional_data,omitempty"`
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
