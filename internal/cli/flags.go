// 1-to-1 реестр всех CLI-флагов из README.md апстрима yt-dlp (334 длинных + 34 коротких).
package cli

import (
	"flag"
	"strings"
)

// FlagSpec описывает один CLI-флаг из README.md.
type FlagSpec struct {
	Name     string
	TakesArg bool
	Desc     string
}

// ExtendedFlags хранит значения расширенных флагов из README.md (включая повторяемые флаги).
type ExtendedFlags struct {
	Values map[string][]string
	Bools  map[string]bool
}

// NewExtendedFlags создаёт пустое хранилище расширенных флагов.
func NewExtendedFlags() *ExtendedFlags {
	return &ExtendedFlags{
		Values: map[string][]string{},
		Bools:  map[string]bool{},
	}
}

// Get возвращает последнее значение флага с любым из указанных имён.
func (e *ExtendedFlags) Get(names ...string) string {
	if e == nil {
		return ""
	}
	for _, n := range names {
		if vals := e.Values[n]; len(vals) > 0 {
			return vals[len(vals)-1]
		}
	}
	return ""
}

// GetAll возвращает все переданные значения для повторяемых флагов (например --add-headers).
func (e *ExtendedFlags) GetAll(names ...string) []string {
	if e == nil {
		return nil
	}
	var out []string
	for _, n := range names {
		out = append(out, e.Values[n]...)
	}
	return out
}

// Bool возвращает true, если хотя бы один из указанных булевых флагов включён.
func (e *ExtendedFlags) Bool(names ...string) bool {
	if e == nil {
		return false
	}
	for _, n := range names {
		if e.Bools[n] {
			return true
		}
	}
	return false
}

// ParseExtractorArgs разбирает все --extractor-args "IE_KEY:ARG1=VAL1;ARG2=VAL2" в карту.
func (e *ExtendedFlags) ParseExtractorArgs() map[string]map[string][]string {
	out := map[string]map[string][]string{}
	for _, raw := range e.GetAll("extractor-args") {
		idx := strings.IndexByte(raw, ':')
		if idx <= 0 {
			continue
		}
		ieKey := strings.ToLower(strings.TrimSpace(raw[:idx]))
		if out[ieKey] == nil {
			out[ieKey] = map[string][]string{}
		}
		for _, pair := range strings.Split(raw[idx+1:], ";") {
			pair = strings.TrimSpace(pair)
			if pair == "" {
				continue
			}
			eq := strings.IndexByte(pair, '=')
			if eq <= 0 {
				out[ieKey][strings.ToLower(pair)] = append(out[ieKey][strings.ToLower(pair)], "true")
				continue
			}
			k := strings.ToLower(strings.TrimSpace(pair[:eq]))
			for _, v := range strings.Split(pair[eq+1:], ",") {
				out[ieKey][k] = append(out[ieKey][k], strings.TrimSpace(v))
			}
		}
	}
	return out
}

type multiStringFlag struct {
	store *ExtendedFlags
	name  string
}

func (m *multiStringFlag) String() string { return m.store.Get(m.name) }
func (m *multiStringFlag) Set(v string) error {
	m.store.Values[m.name] = append(m.store.Values[m.name], v)
	return nil
}

type mapBoolFlag struct {
	store *ExtendedFlags
	name  string
}

func (b *mapBoolFlag) String() string {
	if b.store != nil && b.store.Bools[b.name] {
		return "true"
	}
	return "false"
}
func (b *mapBoolFlag) IsBoolFlag() bool { return true }
func (b *mapBoolFlag) Set(v string) error {
	b.store.Bools[b.name] = strings.ToLower(v) != "false" && v != "0"
	return nil
}

// RegisterAllREADMEFlags регистрирует длинные/короткие алиасы основных опций и все оставшиеся флаги из README.md.
func RegisterAllREADMEFlags(fs *flag.FlagSet, o *options) {
	if o.Extra == nil {
		o.Extra = NewExtendedFlags()
	}
	// Прямые алиасы на поля options:
	fs.StringVar(&o.Output, "output", o.Output, "Output filename template (-o)")
	fs.StringVar(&o.Paths, "paths", o.Paths, "The paths where the files should be downloaded (-P)")
	fs.BoolVar(&o.Silent, "quiet", o.Silent, "Activate quiet mode (-q)")
	fs.BoolVar(&o.IgnoreErrors, "ignore-errors", o.IgnoreErrors, "Ignore download and postprocessing errors (-i)")
	fs.BoolVar(&o.Simulate, "simulate", o.Simulate, "Do not download the video (-s)")
	fs.BoolVar(&o.NoOverwrites, "no-overwrites", o.NoOverwrites, "Do not overwrite any files (-w)")
	fs.BoolVar(&o.ListFormats, "list-formats", o.ListFormats, "List available formats of each video (-F)")
	fs.BoolVar(&o.DumpJSON, "dump-json", o.DumpJSON, "Quiet, but print JSON information for each video (-j)")
	fs.BoolVar(&o.Update, "update", o.Update, "Update this program to the latest version (-U)")
	fs.StringVar(&o.Format, "format", o.Format, "Video format code (-f)")
	fs.BoolVar(&o.ExtractAudio, "extract-audio", o.ExtractAudio, "Convert video files to audio-only files (-x)")
	fs.BoolVar(&o.KeepVideo, "keep-video", o.KeepVideo, "Keep the intermediate video file on disk (-k)")
	fs.StringVar(&o.BatchFile, "batch-file", o.BatchFile, "File containing URLs to download (-a)")
	fs.StringVar(&o.LimitRate, "limit-rate", o.LimitRate, "Maximum download rate in bytes per second (-r)")
	fs.IntVar(&o.ConcurrentFragments, "concurrent-fragments", o.ConcurrentFragments, "Number of fragments of a dash/hlsnative video that should be downloaded concurrently (-N)")
	fs.IntVar(&o.Retries, "R", o.Retries, "Number of retries (--retries)")
	fs.StringVar(&o.PrintTemplate, "O", o.PrintTemplate, "Field name or output template to print (--print)")
	fs.BoolVar(&o.AddMetadata, "embed-metadata", o.AddMetadata, "Embed metadata to the video file (--add-metadata)")

	for _, sp := range READMEFlags {
		if fs.Lookup(sp.Name) != nil {
			continue
		}
		if sp.TakesArg {
			fs.Var(&multiStringFlag{store: o.Extra, name: sp.Name}, sp.Name, sp.Desc)
		} else {
			fs.Var(&mapBoolFlag{store: o.Extra, name: sp.Name}, sp.Name, sp.Desc)
		}
	}
}

// READMEFlags содержит полный 1-to-1 перечень всех опций из godl/README.md.
var READMEFlags = []FlagSpec{
	{Name: "abort-on-error", TakesArg: false, Desc: "Abort downloading of further videos if an"},
	{Name: "abort-on-unavailable-fragments", TakesArg: false, Desc: ""},
	{Name: "add-headers", TakesArg: true, Desc: "Specify a custom HTTP header and its value,"},
	{Name: "age-limit", TakesArg: true, Desc: "Download only videos suitable for the given"},
	{Name: "alias", TakesArg: true, Desc: "Create aliases for an option string. Unless"},
	{Name: "all-formats", TakesArg: false, Desc: "-f all"},
	{Name: "all-subs", TakesArg: false, Desc: "--sub-langs all --write-subs"},
	{Name: "allow-dynamic-mpd", TakesArg: false, Desc: "Process dynamic DASH manifests (default)"},
	{Name: "allow-unplayable-formats", TakesArg: false, Desc: "List unplayable formats also"},
	{Name: "ap-list-mso", TakesArg: false, Desc: "List all supported multiple-system operators"},
	{Name: "ap-mso", TakesArg: true, Desc: "Adobe Pass multiple-system operator (TV"},
	{Name: "ap-password", TakesArg: true, Desc: "Multiple-system operator account password."},
	{Name: "ap-username", TakesArg: true, Desc: "Multiple-system operator account login"},
	{Name: "audio-format", TakesArg: true, Desc: "Format to convert the audio to when -x is"},
	{Name: "audio-multistreams", TakesArg: false, Desc: "Allow multiple audio streams to be merged"},
	{Name: "audio-quality", TakesArg: true, Desc: "Specify ffmpeg audio quality to use when"},
	{Name: "auto-number", TakesArg: false, Desc: "-o \"%(autonumber)s-%(id)s.%(ext)s\""},
	{Name: "autonumber-size", TakesArg: true, Desc: "Use string formatting, e.g. %(autonumber)03d"},
	{Name: "autonumber-start", TakesArg: true, Desc: "Use internal field formatting like %(autonumber+NUMBER)s"},
	{Name: "avconv-location", TakesArg: false, Desc: "--ffmpeg-location"},
	{Name: "batch-file", TakesArg: true, Desc: "File containing URLs to download (\"-\" for"},
	{Name: "bidi-workaround", TakesArg: false, Desc: "Work around terminals that lack"},
	{Name: "break-match-filters", TakesArg: true, Desc: "Same as \"--match-filters\" but stops the"},
	{Name: "break-on-existing", TakesArg: false, Desc: "Stop the download process when encountering"},
	{Name: "break-on-reject", TakesArg: false, Desc: "Use --break-match-filters"},
	{Name: "break-per-input", TakesArg: false, Desc: "Alters --max-downloads, --break-on-existing,"},
	{Name: "buffer-size", TakesArg: true, Desc: "Size of download buffer, e.g. 1024 or 16K"},
	{Name: "cache-dir", TakesArg: true, Desc: "Location in the filesystem where yt-dlp can"},
	{Name: "call-home", TakesArg: false, Desc: "Not implemented"},
	{Name: "check-all-formats", TakesArg: false, Desc: "Check all formats for whether they are"},
	{Name: "check-formats", TakesArg: false, Desc: "Make sure formats are selected only from"},
	{Name: "clean-info-json", TakesArg: false, Desc: "Remove some internal metadata such as"},
	{Name: "clean-infojson", TakesArg: false, Desc: "--clean-info-json"},
	{Name: "client-certificate", TakesArg: true, Desc: "Path to client certificate file in PEM"},
	{Name: "client-certificate-key", TakesArg: true, Desc: ""},
	{Name: "client-certificate-password", TakesArg: true, Desc: ""},
	{Name: "cn-verification-proxy", TakesArg: true, Desc: "Removed alias for --geo-verification-proxy URL"},
	{Name: "color", TakesArg: true, Desc: "Whether to emit color codes in output,"},
	{Name: "compat-options", TakesArg: true, Desc: "Options that can help keep compatibility"},
	{Name: "concat-playlist", TakesArg: true, Desc: "Concatenate videos in a playlist. One of"},
	{Name: "concurrent-fragments", TakesArg: true, Desc: "Number of fragments of a dash/hlsnative"},
	{Name: "config-locations", TakesArg: true, Desc: "Location of the main configuration file;"},
	{Name: "console-title", TakesArg: false, Desc: "Display progress in console titlebar"},
	{Name: "continue", TakesArg: false, Desc: "Resume partially downloaded files/fragments"},
	{Name: "convert-subs", TakesArg: true, Desc: "Convert the subtitles to another format"},
	{Name: "convert-thumbnails", TakesArg: true, Desc: "Convert the thumbnails to another format"},
	{Name: "cookies", TakesArg: true, Desc: "Netscape formatted file to read cookies from"},
	{Name: "cookies-from-browser", TakesArg: true, Desc: ""},
	{Name: "date", TakesArg: true, Desc: "Download only videos uploaded on this date."},
	{Name: "dateafter", TakesArg: true, Desc: "Download only videos uploaded on or after"},
	{Name: "datebefore", TakesArg: true, Desc: "Download only videos uploaded on or before"},
	{Name: "default-search", TakesArg: true, Desc: "Use this prefix for unqualified URLs. E.g."},
	{Name: "download-archive", TakesArg: true, Desc: "Download only videos not listed in the"},
	{Name: "download-sections", TakesArg: true, Desc: "Download only chapters that match the"},
	{Name: "downloader", TakesArg: true, Desc: "Name or path of the external downloader to"},
	{Name: "downloader-args", TakesArg: true, Desc: "Give these arguments to the external"},
	{Name: "dump-headers", TakesArg: false, Desc: "--print-traffic"},
	{Name: "dump-intermediate-pages", TakesArg: false, Desc: "--dump-pages"},
	{Name: "dump-json", TakesArg: false, Desc: "Quiet, but print JSON information for each"},
	{Name: "dump-pages", TakesArg: false, Desc: "Print downloaded pages encoded using base64"},
	{Name: "dump-single-json", TakesArg: false, Desc: "Quiet, but print JSON information for each"},
	{Name: "dump-user-agent", TakesArg: false, Desc: "No longer supported"},
	{Name: "embed-chapters", TakesArg: false, Desc: "Add chapter markers to the video file"},
	{Name: "embed-info-json", TakesArg: false, Desc: "Embed the infojson as an attachment to"},
	{Name: "embed-metadata", TakesArg: false, Desc: "Embed metadata to the video file. Also"},
	{Name: "embed-subs", TakesArg: false, Desc: "Embed subtitles in the video (only for mp4,"},
	{Name: "embed-thumbnail", TakesArg: false, Desc: "Embed thumbnail in the video as cover art"},
	{Name: "enable-file-urls", TakesArg: false, Desc: "Enable file:// URLs. This is disabled by"},
	{Name: "encoding", TakesArg: true, Desc: "Force the specified encoding (experimental)"},
	{Name: "exec", TakesArg: true, Desc: "Execute a command, optionally prefixed with"},
	{Name: "exec-before-download", TakesArg: true, Desc: "--exec \"before_dl:CMD\""},
	{Name: "extract-audio", TakesArg: false, Desc: "Convert video files to audio-only files"},
	{Name: "extractor-args", TakesArg: true, Desc: "Pass ARGS arguments to the IE_KEY extractor."},
	{Name: "extractor-descriptions", TakesArg: false, Desc: "Output descriptions of all supported"},
	{Name: "extractor-retries", TakesArg: true, Desc: "Number of retries for known extractor errors"},
	{Name: "ffmpeg-location", TakesArg: true, Desc: "Location of the ffmpeg binary; either the"},
	{Name: "file-access-retries", TakesArg: true, Desc: "Number of times to retry on file access"},
	{Name: "fixup", TakesArg: true, Desc: "Automatically correct known faults of the"},
	{Name: "flat-playlist", TakesArg: false, Desc: "Do not extract a playlist's URL result"},
	{Name: "force-generic-extractor", TakesArg: false, Desc: "--ies generic,default"},
	{Name: "force-ipv4", TakesArg: false, Desc: "Make all connections via IPv4"},
	{Name: "force-ipv6", TakesArg: false, Desc: "Make all connections via IPv6"},
	{Name: "force-keyframes-at-cuts", TakesArg: false, Desc: "Force keyframes at cuts when"},
	{Name: "force-overwrites", TakesArg: false, Desc: "Overwrite all video and metadata files. This"},
	{Name: "force-write-archive", TakesArg: false, Desc: "Force download archive entries to be written"},
	{Name: "force-write-download-archive", TakesArg: false, Desc: "--force-write-archive"},
	{Name: "format", TakesArg: true, Desc: "Video format code, see \"FORMAT SELECTION\""},
	{Name: "format-sort", TakesArg: true, Desc: "Sort the formats by the fields given, see"},
	{Name: "format-sort-force", TakesArg: false, Desc: "Force user specified sort order to have"},
	{Name: "format-sort-reset", TakesArg: false, Desc: "Disregard previous user specified sort order"},
	{Name: "fragment-retries", TakesArg: true, Desc: "Number of retries for a fragment (default is"},
	{Name: "geo-bypass", TakesArg: false, Desc: "--xff \"default\""},
	{Name: "geo-bypass-country", TakesArg: true, Desc: "--xff CODE"},
	{Name: "geo-bypass-ip-block", TakesArg: true, Desc: "--xff IP_BLOCK"},
	{Name: "geo-verification-proxy", TakesArg: true, Desc: "Use this proxy to verify the IP address for"},
	{Name: "get-description", TakesArg: false, Desc: "--print description"},
	{Name: "get-duration", TakesArg: false, Desc: "--print duration_string"},
	{Name: "get-filename", TakesArg: false, Desc: "--print filename"},
	{Name: "get-format", TakesArg: false, Desc: "--print format"},
	{Name: "get-id", TakesArg: false, Desc: "--print id"},
	{Name: "get-thumbnail", TakesArg: false, Desc: "--print thumbnail"},
	{Name: "get-title", TakesArg: false, Desc: "--print title"},
	{Name: "get-url", TakesArg: false, Desc: "--print urls"},
	{Name: "help", TakesArg: false, Desc: "Print this help text and exit"},
	{Name: "hls-prefer-ffmpeg", TakesArg: false, Desc: "--downloader \"m3u8:ffmpeg\""},
	{Name: "hls-prefer-native", TakesArg: false, Desc: "--downloader \"m3u8:native\""},
	{Name: "hls-split-discontinuity", TakesArg: false, Desc: "Split HLS playlists to different formats at"},
	{Name: "hls-use-mpegts", TakesArg: false, Desc: "Use the mpegts container for HLS videos;"},
	{Name: "http-chunk-size", TakesArg: true, Desc: "Size of a chunk for chunk-based HTTP"},
	{Name: "id", TakesArg: false, Desc: "-o \"%(id)s.%(ext)s\""},
	{Name: "ignore-config", TakesArg: false, Desc: "Don't load any more configuration files"},
	{Name: "ignore-dynamic-mpd", TakesArg: false, Desc: "Do not process dynamic DASH manifests"},
	{Name: "ignore-errors", TakesArg: false, Desc: "Ignore download and postprocessing errors."},
	{Name: "ignore-no-formats-error", TakesArg: false, Desc: "Ignore \"No video formats\" error. Useful for"},
	{Name: "impersonate", TakesArg: true, Desc: "Client to impersonate for requests. E.g."},
	{Name: "include-ads", TakesArg: false, Desc: "No longer supported"},
	{Name: "js-runtimes", TakesArg: true, Desc: "Additional JavaScript runtime to enable,"},
	{Name: "keep-fragments", TakesArg: false, Desc: "Keep downloaded fragments on disk after"},
	{Name: "keep-video", TakesArg: false, Desc: "Keep the intermediate video file on disk"},
	{Name: "lazy-playlist", TakesArg: false, Desc: "Process entries in the playlist as they are"},
	{Name: "legacy-server-connect", TakesArg: false, Desc: "Explicitly allow HTTPS connection to servers"},
	{Name: "limit-rate", TakesArg: true, Desc: "Maximum download rate in bytes per second,"},
	{Name: "list-extractors", TakesArg: false, Desc: "List all supported extractors and exit"},
	{Name: "list-formats", TakesArg: false, Desc: "List available formats of each video."},
	{Name: "list-formats-as-table", TakesArg: false, Desc: "--compat-options -list-formats [Default]"},
	{Name: "list-formats-old", TakesArg: false, Desc: "--compat-options list-formats (Alias: --no-list-formats-as-table)"},
	{Name: "list-impersonate-targets", TakesArg: false, Desc: "List available clients to impersonate."},
	{Name: "list-subs", TakesArg: false, Desc: "List available subtitles of each video."},
	{Name: "list-thumbnails", TakesArg: false, Desc: "List available thumbnails of each video."},
	{Name: "literal", TakesArg: false, Desc: "-o \"%(title)s-%(id)s.%(ext)s\""},
	{Name: "live-from-start", TakesArg: false, Desc: "Download livestreams from the start."},
	{Name: "load-info-json", TakesArg: true, Desc: "JSON file containing the video information"},
	{Name: "load-pages", TakesArg: false, Desc: "Load pages dumped by --write-pages"},
	{Name: "mark-watched", TakesArg: false, Desc: "Mark videos watched (even with --simulate)"},
	{Name: "match-filters", TakesArg: true, Desc: "Generic video filter. Any \"OUTPUT TEMPLATE\""},
	{Name: "match-title", TakesArg: true, Desc: "--match-filters \"title ~= (?i)REGEX\""},
	{Name: "max-downloads", TakesArg: true, Desc: "Abort after downloading NUMBER files"},
	{Name: "max-filesize", TakesArg: true, Desc: "Abort download if filesize is larger than"},
	{Name: "max-sleep-interval", TakesArg: true, Desc: "Maximum number of seconds to sleep. Can only"},
	{Name: "max-views", TakesArg: true, Desc: "--match-filters \"view_count <=? COUNT\""},
	{Name: "merge-output-format", TakesArg: true, Desc: "Containers that may be used when merging"},
	{Name: "metadata-from-title", TakesArg: true, Desc: "--parse-metadata \"%(title)s:FORMAT\""},
	{Name: "min-filesize", TakesArg: true, Desc: "Abort download if filesize is smaller than"},
	{Name: "min-views", TakesArg: true, Desc: "--match-filters \"view_count >=? COUNT\""},
	{Name: "mtime", TakesArg: false, Desc: "Use the Last-modified header to set the file"},
	{Name: "netrc", TakesArg: false, Desc: "Use .netrc authentication data"},
	{Name: "netrc-cmd", TakesArg: true, Desc: "Command to execute to get the credentials"},
	{Name: "netrc-location", TakesArg: true, Desc: "Location of .netrc authentication data;"},
	{Name: "newline", TakesArg: false, Desc: "Output progress bar as new lines"},
	{Name: "no-abort-on-error", TakesArg: false, Desc: "Continue with next video on download errors;"},
	{Name: "no-allow-unplayable-formats", TakesArg: false, Desc: "Default"},
	{Name: "no-audio-multistreams", TakesArg: false, Desc: "Only one audio stream is downloaded for each"},
	{Name: "no-batch-file", TakesArg: false, Desc: "Do not read URLs from batch file (default)"},
	{Name: "no-break-match-filters", TakesArg: false, Desc: "Do not use any --break-match-filters (default)"},
	{Name: "no-break-on-existing", TakesArg: false, Desc: "Do not stop the download process when"},
	{Name: "no-break-per-input", TakesArg: false, Desc: "--break-on-existing and similar options"},
	{Name: "no-cache-dir", TakesArg: false, Desc: "Disable filesystem caching"},
	{Name: "no-call-home", TakesArg: false, Desc: "Default"},
	{Name: "no-check-certificates", TakesArg: false, Desc: "Suppress HTTPS certificate validation"},
	{Name: "no-check-formats", TakesArg: false, Desc: "Do not check that the formats are actually"},
	{Name: "no-clean-info-json", TakesArg: false, Desc: "Write all fields to the infojson"},
	{Name: "no-clean-infojson", TakesArg: false, Desc: "--no-clean-info-json"},
	{Name: "no-colors", TakesArg: false, Desc: "--color no_color"},
	{Name: "no-config-locations", TakesArg: false, Desc: "Do not load any custom configuration files"},
	{Name: "no-continue", TakesArg: false, Desc: "Do not resume partially downloaded"},
	{Name: "no-cookies", TakesArg: false, Desc: "Do not read/dump cookies from/to file"},
	{Name: "no-cookies-from-browser", TakesArg: false, Desc: "Do not load cookies from browser (default)"},
	{Name: "no-download-archive", TakesArg: false, Desc: "Do not use archive file (default)"},
	{Name: "no-embed-chapters", TakesArg: false, Desc: "Do not add chapter markers (default) (Alias:"},
	{Name: "no-embed-info-json", TakesArg: false, Desc: "Do not embed the infojson as an attachment"},
	{Name: "no-embed-metadata", TakesArg: false, Desc: "Do not add metadata to file (default)"},
	{Name: "no-embed-subs", TakesArg: false, Desc: "Do not embed subtitles (default)"},
	{Name: "no-embed-thumbnail", TakesArg: false, Desc: "Do not embed thumbnail (default)"},
	{Name: "no-exec", TakesArg: false, Desc: "Remove any previously defined --exec"},
	{Name: "no-exec-before-download", TakesArg: false, Desc: "--no-exec"},
	{Name: "no-flat-playlist", TakesArg: false, Desc: "Fully extract the videos of a playlist"},
	{Name: "no-force-keyframes-at-cuts", TakesArg: false, Desc: "Do not force keyframes around the chapters"},
	{Name: "no-force-overwrites", TakesArg: false, Desc: "Do not overwrite the video, but overwrite"},
	{Name: "no-format-sort-force", TakesArg: false, Desc: "Some fields have precedence over the user"},
	{Name: "no-geo-bypass", TakesArg: false, Desc: "--xff \"never\""},
	{Name: "no-hls-split-discontinuity", TakesArg: false, Desc: "Do not split HLS playlists into different"},
	{Name: "no-hls-use-mpegts", TakesArg: false, Desc: "Do not use the mpegts container for HLS"},
	{Name: "no-ignore-no-formats-error", TakesArg: false, Desc: "Throw error when no downloadable video"},
	{Name: "no-include-ads", TakesArg: false, Desc: "Default"},
	{Name: "no-js-runtimes", TakesArg: false, Desc: "Clear JavaScript runtimes to enable,"},
	{Name: "no-keep-fragments", TakesArg: false, Desc: "Delete downloaded fragments after"},
	{Name: "no-keep-video", TakesArg: false, Desc: "Delete the intermediate video file after"},
	{Name: "no-lazy-playlist", TakesArg: false, Desc: "Process videos in the playlist only after"},
	{Name: "no-live-from-start", TakesArg: false, Desc: "Download livestreams from the current time"},
	{Name: "no-mark-watched", TakesArg: false, Desc: "Do not mark videos watched (default)"},
	{Name: "no-match-filters", TakesArg: false, Desc: "Do not use any --match-filters (default)"},
	{Name: "no-mtime", TakesArg: false, Desc: "Do not use the Last-modified header to set"},
	{Name: "no-overwrites", TakesArg: false, Desc: "Do not overwrite any files"},
	{Name: "no-part", TakesArg: false, Desc: "Do not use .part files - write directly into"},
	{Name: "no-playlist", TakesArg: false, Desc: "Download only the video, if the URL refers"},
	{Name: "no-playlist-reverse", TakesArg: false, Desc: "Default"},
	{Name: "no-plugin-dirs", TakesArg: false, Desc: "Clear plugin directories to search,"},
	{Name: "no-post-overwrites", TakesArg: false, Desc: "Do not overwrite post-processed files"},
	{Name: "no-prefer-free-formats", TakesArg: false, Desc: "Don't give any special preference to free"},
	{Name: "no-progress", TakesArg: false, Desc: "Do not print progress bar"},
	{Name: "no-quiet", TakesArg: false, Desc: "Deactivate quiet mode. (Default)"},
	{Name: "no-remote-components", TakesArg: false, Desc: "Disallow fetching of all remote components,"},
	{Name: "no-remove-chapters", TakesArg: false, Desc: "Do not remove any chapters from the file"},
	{Name: "no-resize-buffer", TakesArg: false, Desc: "Do not automatically adjust the buffer size"},
	{Name: "no-restrict-filenames", TakesArg: false, Desc: "Allow Unicode characters, \"&\" and spaces in"},
	{Name: "no-simulate", TakesArg: false, Desc: "Download the video even if printing/listing"},
	{Name: "no-split-chapters", TakesArg: false, Desc: "Do not split video based on chapters (default)"},
	{Name: "no-split-tracks", TakesArg: false, Desc: "--no-split-chapters"},
	{Name: "no-sponskrub", TakesArg: false, Desc: "--no-sponsorblock"},
	{Name: "no-sponskrub-cut", TakesArg: false, Desc: "--sponsorblock-remove -all"},
	{Name: "no-sponskrub-force", TakesArg: false, Desc: "Not applicable"},
	{Name: "no-sponsorblock", TakesArg: false, Desc: "Disable both --sponsorblock-mark and"},
	{Name: "no-update", TakesArg: false, Desc: "Do not check for updates (default)"},
	{Name: "no-video-multistreams", TakesArg: false, Desc: "Only one video stream is downloaded for each"},
	{Name: "no-wait-for-video", TakesArg: false, Desc: "Do not wait for scheduled streams (default)"},
	{Name: "no-warnings", TakesArg: false, Desc: "Ignore warnings"},
	{Name: "no-windows-filenames", TakesArg: false, Desc: "Sanitize filenames only minimally"},
	{Name: "no-write-annotations", TakesArg: false, Desc: "Default"},
	{Name: "no-write-auto-subs", TakesArg: false, Desc: "Do not write auto-generated subtitles"},
	{Name: "no-write-comments", TakesArg: false, Desc: "Do not retrieve video comments unless the"},
	{Name: "no-write-description", TakesArg: false, Desc: "Do not write video description (default)"},
	{Name: "no-write-info-json", TakesArg: false, Desc: "Do not write video metadata (default)"},
	{Name: "no-write-playlist-metafiles", TakesArg: false, Desc: "Do not write playlist metadata when using"},
	{Name: "no-write-srt", TakesArg: false, Desc: "--no-write-subs"},
	{Name: "no-write-subs", TakesArg: false, Desc: "Do not write subtitle file (default)"},
	{Name: "no-write-thumbnail", TakesArg: false, Desc: "Do not write thumbnail image to disk (default)"},
	{Name: "output", TakesArg: true, Desc: "Output filename template; see \"OUTPUT"},
	{Name: "output-na-placeholder", TakesArg: true, Desc: "Placeholder for unavailable fields in"},
	{Name: "parse-metadata", TakesArg: true, Desc: ""},
	{Name: "part", TakesArg: false, Desc: "Use .part files instead of writing directly"},
	{Name: "password", TakesArg: true, Desc: "Account password. If this option is left"},
	{Name: "paths", TakesArg: true, Desc: "The paths where the files should be"},
	{Name: "playlist-end", TakesArg: true, Desc: "-I :NUMBER"},
	{Name: "playlist-items", TakesArg: true, Desc: "Comma-separated playlist_index of the items"},
	{Name: "playlist-random", TakesArg: false, Desc: "Download playlist videos in random order"},
	{Name: "playlist-reverse", TakesArg: false, Desc: "-I ::-1"},
	{Name: "playlist-start", TakesArg: true, Desc: "-I NUMBER:"},
	{Name: "plugin-dirs", TakesArg: true, Desc: "Path to an additional directory to search"},
	{Name: "post-overwrites", TakesArg: false, Desc: "Overwrite post-processed files (default)"},
	{Name: "postprocessor-args", TakesArg: true, Desc: "Give these arguments to the postprocessors."},
	{Name: "prefer-avconv", TakesArg: false, Desc: "avconv is not officially supported by yt-dlp (Alias: --no-prefer-ffmpeg)"},
	{Name: "prefer-ffmpeg", TakesArg: false, Desc: "Default (Alias: --no-prefer-avconv)"},
	{Name: "prefer-free-formats", TakesArg: false, Desc: "Prefer video formats with free containers"},
	{Name: "prefer-insecure", TakesArg: false, Desc: "Use an unencrypted connection to retrieve"},
	{Name: "prefer-unsecure", TakesArg: false, Desc: "--prefer-insecure"},
	{Name: "preset-alias", TakesArg: true, Desc: "Applies a predefined set of options. e.g."},
	{Name: "print", TakesArg: true, Desc: "Field name or output template to print to"},
	{Name: "print-json", TakesArg: false, Desc: "-j --no-simulate"},
	{Name: "print-to-file", TakesArg: true, Desc: ""},
	{Name: "print-traffic", TakesArg: false, Desc: "Display sent and read HTTP traffic"},
	{Name: "progress", TakesArg: false, Desc: "Show progress bar, even if in quiet mode"},
	{Name: "progress-delta", TakesArg: true, Desc: "Time between progress output (default: 0)"},
	{Name: "progress-template", TakesArg: true, Desc: ""},
	{Name: "proxy", TakesArg: true, Desc: "Use the specified HTTP/HTTPS/SOCKS proxy. To"},
	{Name: "quiet", TakesArg: false, Desc: "Activate quiet mode. If used with --verbose,"},
	{Name: "rate-limit", TakesArg: true, Desc: "--limit-rate RATE"},
	{Name: "recode-video", TakesArg: true, Desc: "Re-encode the video into another format if"},
	{Name: "referer", TakesArg: true, Desc: "--add-headers \"Referer:URL\""},
	{Name: "reject-title", TakesArg: true, Desc: "--match-filters \"title !~= (?i)REGEX\""},
	{Name: "remote-components", TakesArg: true, Desc: "Remote components to allow yt-dlp to fetch"},
	{Name: "remove-chapters", TakesArg: true, Desc: "Remove chapters whose title matches the"},
	{Name: "remux-video", TakesArg: true, Desc: "Remux the video into another container if"},
	{Name: "replace-in-metadata", TakesArg: true, Desc: ""},
	{Name: "resize-buffer", TakesArg: false, Desc: "The buffer size is automatically resized"},
	{Name: "restrict-filenames", TakesArg: false, Desc: "Restrict filenames to only ASCII characters,"},
	{Name: "retries", TakesArg: true, Desc: "Number of retries (default is 10), or"},
	{Name: "retry-sleep", TakesArg: true, Desc: "Time to sleep between retries in seconds"},
	{Name: "rm-cache-dir", TakesArg: false, Desc: "Delete all filesystem cache files"},
	{Name: "simulate", TakesArg: false, Desc: "Do not download the video and do not write"},
	{Name: "skip-download", TakesArg: false, Desc: "Do not download the video but write all"},
	{Name: "skip-playlist-after-errors", TakesArg: true, Desc: "Number of allowed failures until the rest of"},
	{Name: "skip-unavailable-fragments", TakesArg: false, Desc: "Skip unavailable fragments for DASH,"},
	{Name: "sleep-interval", TakesArg: true, Desc: "Number of seconds to sleep before each"},
	{Name: "sleep-requests", TakesArg: true, Desc: "Number of seconds to sleep between requests"},
	{Name: "sleep-subtitles", TakesArg: true, Desc: "Number of seconds to sleep before each"},
	{Name: "socket-timeout", TakesArg: true, Desc: "Time to wait before giving up, in seconds"},
	{Name: "source-address", TakesArg: true, Desc: "Client-side IP address to bind to"},
	{Name: "split-chapters", TakesArg: false, Desc: "Split video into multiple files based on"},
	{Name: "split-tracks", TakesArg: false, Desc: "--split-chapters"},
	{Name: "sponskrub", TakesArg: false, Desc: "--sponsorblock-mark all"},
	{Name: "sponskrub-args", TakesArg: false, Desc: "Not applicable"},
	{Name: "sponskrub-cut", TakesArg: false, Desc: "--sponsorblock-remove all"},
	{Name: "sponskrub-force", TakesArg: false, Desc: "Not applicable"},
	{Name: "sponskrub-location", TakesArg: false, Desc: "Not applicable"},
	{Name: "sponsorblock-api", TakesArg: true, Desc: "SponsorBlock API location, defaults to"},
	{Name: "sponsorblock-chapter-title", TakesArg: true, Desc: ""},
	{Name: "sponsorblock-mark", TakesArg: true, Desc: "SponsorBlock categories to create chapters"},
	{Name: "sponsorblock-remove", TakesArg: true, Desc: "SponsorBlock categories to be removed from"},
	{Name: "srt-lang", TakesArg: true, Desc: "--sub-langs LANGS"},
	{Name: "sub-format", TakesArg: true, Desc: "Subtitle format; accepts formats preference"},
	{Name: "sub-langs", TakesArg: true, Desc: "Languages of the subtitles to download (can"},
	{Name: "test", TakesArg: false, Desc: "Download only part of video for testing extractors"},
	{Name: "throttled-rate", TakesArg: true, Desc: "Minimum download rate in bytes per second"},
	{Name: "title", TakesArg: false, Desc: "-o \"%(title)s-%(id)s.%(ext)s\""},
	{Name: "trim-file-names", TakesArg: true, Desc: "--trim-filenames LENGTH"},
	{Name: "trim-filenames", TakesArg: true, Desc: "Limit the filename length (excluding"},
	{Name: "twofactor", TakesArg: true, Desc: "Two-factor authentication code"},
	{Name: "update", TakesArg: false, Desc: "Update this program to the latest version"},
	{Name: "update-to", TakesArg: true, Desc: "Upgrade/downgrade to a specific version."},
	{Name: "use-extractors", TakesArg: true, Desc: "Extractor names to use separated by commas."},
	{Name: "use-postprocessor", TakesArg: true, Desc: ""},
	{Name: "user-agent", TakesArg: true, Desc: "--add-headers \"User-Agent:UA\""},
	{Name: "username", TakesArg: true, Desc: "Login with this account ID"},
	{Name: "verbose", TakesArg: false, Desc: "Print various debugging information"},
	{Name: "version", TakesArg: false, Desc: "Print program version and exit"},
	{Name: "video-multistreams", TakesArg: false, Desc: "Allow multiple video streams to be merged"},
	{Name: "video-password", TakesArg: true, Desc: "Video-specific password"},
	{Name: "wait-for-video", TakesArg: true, Desc: "Wait for scheduled streams to become"},
	{Name: "windows-filenames", TakesArg: false, Desc: "Force filenames to be Windows-compatible"},
	{Name: "write-all-thumbnails", TakesArg: false, Desc: "Write all thumbnail image formats to disk"},
	{Name: "write-annotations", TakesArg: false, Desc: "No supported site has annotations now"},
	{Name: "write-auto-subs", TakesArg: false, Desc: "Write automatically generated subtitle file"},
	{Name: "write-comments", TakesArg: false, Desc: "Retrieve video comments to be placed in the"},
	{Name: "write-description", TakesArg: false, Desc: "Write video description to a .description file"},
	{Name: "write-desktop-link", TakesArg: false, Desc: "Write a .desktop Linux internet shortcut"},
	{Name: "write-info-json", TakesArg: false, Desc: "Write video metadata to a .info.json file"},
	{Name: "write-link", TakesArg: false, Desc: "Write an internet shortcut file, depending"},
	{Name: "write-pages", TakesArg: false, Desc: "Write downloaded intermediary pages to files"},
	{Name: "write-playlist-metafiles", TakesArg: false, Desc: "Write playlist metadata in addition to the"},
	{Name: "write-srt", TakesArg: false, Desc: "--write-subs"},
	{Name: "write-subs", TakesArg: false, Desc: "Write subtitle file"},
	{Name: "write-thumbnail", TakesArg: false, Desc: "Write thumbnail image to disk"},
	{Name: "write-url-link", TakesArg: false, Desc: "Write a .url Windows internet shortcut. The"},
	{Name: "write-webloc-link", TakesArg: false, Desc: "Write a .webloc macOS internet shortcut"},
	{Name: "xattr-set-filesize", TakesArg: false, Desc: "No longer supported"},
	{Name: "xattrs", TakesArg: false, Desc: "Write metadata to the video file's xattrs"},
	{Name: "xff", TakesArg: true, Desc: "How to fake X-Forwarded-For HTTP header to"},
	{Name: "yes-overwrites", TakesArg: false, Desc: "--force-overwrites"},
	{Name: "yes-playlist", TakesArg: false, Desc: "Download the playlist, if the URL refers to"},
	{Name: "youtube-include-dash-manifest", TakesArg: false, Desc: "Default (Alias: --no-youtube-skip-dash-manifest)"},
	{Name: "youtube-include-hls-manifest", TakesArg: false, Desc: "Default (Alias: --no-youtube-skip-hls-manifest)"},
	{Name: "youtube-print-sig-code", TakesArg: false, Desc: "Removed testing functionality"},
	{Name: "youtube-skip-dash-manifest", TakesArg: false, Desc: "Removed alias for --extractor-args \"youtube:skip=dash\" (Alias: --no-youtube-include-dash-manifest)"},
	{Name: "youtube-skip-hls-manifest", TakesArg: false, Desc: "Removed alias for --extractor-args \"youtube:skip=hls\" (Alias: --no-youtube-include-hls-manifest)"},
	{Name: "2", TakesArg: true, Desc: "Two-factor authentication code"},
	{Name: "4", TakesArg: false, Desc: "Make all connections via IPv4"},
	{Name: "6", TakesArg: false, Desc: "Make all connections via IPv6"},
	{Name: "A", TakesArg: false, Desc: "-o \"%(autonumber)s-%(id)s.%(ext)s\""},
	{Name: "C", TakesArg: false, Desc: "Not implemented"},
	{Name: "F", TakesArg: false, Desc: "List available formats of each video."},
	{Name: "I", TakesArg: true, Desc: "Comma-separated playlist_index of the items"},
	{Name: "J", TakesArg: false, Desc: "Quiet, but print JSON information for each"},
	{Name: "N", TakesArg: true, Desc: "Number of fragments of a dash/hlsnative"},
	{Name: "O", TakesArg: true, Desc: "Field name or output template to print to"},
	{Name: "P", TakesArg: true, Desc: "The paths where the files should be"},
	{Name: "R", TakesArg: true, Desc: "Number of retries (default is 10), or"},
	{Name: "S", TakesArg: true, Desc: "Sort the formats by the fields given, see"},
	{Name: "U", TakesArg: false, Desc: "Update this program to the latest version"},
	{Name: "a", TakesArg: true, Desc: "File containing URLs to download (\"-\" for"},
	{Name: "c", TakesArg: false, Desc: "Resume partially downloaded files/fragments"},
	{Name: "e", TakesArg: false, Desc: "--print title"},
	{Name: "f", TakesArg: true, Desc: "Video format code, see \"FORMAT SELECTION\""},
	{Name: "g", TakesArg: false, Desc: "--print urls"},
	{Name: "i", TakesArg: false, Desc: "Ignore download and postprocessing errors."},
	{Name: "j", TakesArg: false, Desc: "Quiet, but print JSON information for each"},
	{Name: "k", TakesArg: false, Desc: "Keep the intermediate video file on disk"},
	{Name: "l", TakesArg: false, Desc: "-o \"%(title)s-%(id)s.%(ext)s\""},
	{Name: "n", TakesArg: false, Desc: "Use .netrc authentication data"},
	{Name: "o", TakesArg: true, Desc: "Output filename template; see \"OUTPUT"},
	{Name: "p", TakesArg: true, Desc: "Account password. If this option is left"},
	{Name: "q", TakesArg: false, Desc: "Activate quiet mode. If used with --verbose,"},
	{Name: "r", TakesArg: true, Desc: "Maximum download rate in bytes per second,"},
	{Name: "s", TakesArg: false, Desc: "Do not download the video and do not write"},
	{Name: "t", TakesArg: true, Desc: "Applies a predefined set of options. e.g."},
	{Name: "u", TakesArg: true, Desc: "Login with this account ID"},
	{Name: "v", TakesArg: false, Desc: "Print various debugging information"},
	{Name: "w", TakesArg: false, Desc: "Do not overwrite any files"},
	{Name: "x", TakesArg: false, Desc: "Convert video files to audio-only files"},
}
