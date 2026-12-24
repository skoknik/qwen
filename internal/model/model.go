// Package model — базовые типы godl (аналог info_dict из yt-dlp).
package model

// Format — один доступный формат (поток) видео/аудио.
type Format struct {
	ID         string  `json:"format_id"`
	URL        string  `json:"url"`
	Ext        string  `json:"ext"`
	MIMEType   string  `json:"mime_type,omitempty"`
	VCodec     string  `json:"vcodec,omitempty"`
	ACodec     string  `json:"acodec,omitempty"`
	Protocol   string  `json:"protocol,omitempty"`
	Width      int     `json:"width,omitempty"`
	Height     int     `json:"height,omitempty"`
	FPS        float64 `json:"fps,omitempty"`
	Filesize   int64   `json:"filesize,omitempty"`
	TBR        float64 `json:"tbr,omitempty"` // битрейт, kbit/s
	Quality    int     `json:"quality"`       // эвристика приоритета (yt-dlp style)
	HasVideo   bool    `json:"has_video"`
	HasAudio   bool    `json:"has_audio"`
	IsAdaptive bool    `json:"is_adaptive,omitempty"`
	Label      string  `json:"label,omitempty"`
}

// Subtitle — дорожка субтитров.
type Subtitle struct {
	Lang string `json:"lang"`
	URL  string `json:"url"`
	Ext  string `json:"ext"`
}

// VideoInfo — результат работы экстрактора (аналог info_dict).
type VideoInfo struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"webpage_url,omitempty"`
	Extractor   string     `json:"extractor"`
	Duration    float64    `json:"duration,omitempty"`
	Uploader    string     `json:"uploader,omitempty"`
	ViewCount   int64      `json:"view_count,omitempty"`
	Thumbnail   string     `json:"thumbnail,omitempty"`
	Description string     `json:"description,omitempty"`
	Formats     []Format   `json:"formats"`
	Subtitles   []Subtitle `json:"subtitles,omitempty"`
	// Если это плейлист/множество:
	Entries   []*VideoInfo `json:"entries,omitempty"`
	Playlist  string       `json:"playlist_title,omitempty"`
	Requested bool         `json:"-"` // уже выбран конкретный entry

	WebpageURL     string         `json:"webpage_url_full,omitempty"`
	AdditionalData map[string]any `json:"additional_data,omitempty"`
}
