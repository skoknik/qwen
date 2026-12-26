package cli

import (
	"fmt"
	"strings"
)

// CompletionFlag описывает один CLI-флаг godl для генерации shell completions.
type CompletionFlag struct {
	Long   string
	Short  string
	Desc   string
	Values []string
}

// CompletionFlags содержит актуальный реестр флагов CLI godl для bash, zsh и fish.
var CompletionFlags = []CompletionFlag{
	{Long: "version", Desc: "Print godl version and exit"},
	{Long: "list-extractors", Desc: "List all supported extractors and exit"},
	{Long: "completion", Desc: "Generate shell completion script", Values: []string{"bash", "zsh", "fish"}},
	{Long: "rm-cache-dir", Desc: "Delete all filesystem cache files"},
	{Long: "config-locations", Desc: "Location of the main configuration file"},
	{Long: "ignore-config", Desc: "Do not read standard configuration files"},
	{Long: "skip-download", Desc: "Do not download the video"},
	{Long: "print", Desc: "Print metadata template instead of downloading"},
	{Long: "write-info-json", Desc: "Write video metadata to a .info.json file"},
	{Long: "write-description", Desc: "Write video description to a .description file"},
	{Long: "format", Short: "f", Desc: "Video format code selector"},
	{Long: "format-sort", Short: "S", Desc: "Sort formats by given fields (e.g. res:1080,codec:h264,+size)"},
	{Long: "match-filter", Desc: "Generic video filter (e.g. 'duration < 600 & !is_live')"},
	{Long: "compat-options", Desc: "Compatibility options", Values: []string{"all", "youtube-dl", "youtube-dlc", "filename", "format-sort", "format-spec", "no-live-chat", "no-direct-merge", "playlist-index", "list-formats"}},
	{Long: "use-postprocessor", Desc: "Enable custom postprocessor NAME[:ARGS]"},
	{Long: "merge-output-format", Desc: "Container for merged streams", Values: []string{"mp4", "mkv", "webm", "ogg", "flv"}},
	{Long: "audio-format", Desc: "Target audio format for -x", Values: []string{"mp3", "m4a", "opus", "flac", "wav", "aac", "vorbis"}},
	{Long: "audio-quality", Desc: "FFmpeg audio quality (0..10)"},
	{Long: "remux-video", Desc: "Remux video into another container", Values: []string{"mp4", "mkv", "webm", "mov"}},
	{Long: "add-metadata", Desc: "Embed metadata into media file"},
	{Long: "embed-thumbnail", Desc: "Embed thumbnail as cover art"},
	{Long: "xattrs", Desc: "Write metadata to file extended attributes"},
	{Long: "sponsorblock-mark", Desc: "Mark SponsorBlock chapters", Values: []string{"all", "sponsor", "intro", "outro", "selfpromo", "interaction"}},
	{Long: "remove-chapters", Desc: "Remove chapters matching regex"},
	{Long: "parse-metadata", Desc: "Parse additional metadata from fields"},
	{Long: "exec", Desc: "Execute command after downloading"},
	{Long: "cookies", Desc: "Netscape cookies.txt or JSON cookie file"},
	{Long: "cookies-from-browser", Desc: "Load cookies from browser profile", Values: []string{"chrome", "chromium", "firefox", "brave", "edge"}},
	{Long: "download-archive", Desc: "Download only videos not listed in archive file"},
	{Long: "playlist-items", Desc: "Playlist video items to download"},
	{Long: "no-playlist", Desc: "Download only the video, ignoring playlist"},
	{Long: "write-subs", Desc: "Download subtitle files"},
	{Long: "sub-langs", Desc: "Languages of subtitles to download"},
	{Long: "convert-subs", Desc: "Convert subtitles to another format", Values: []string{"srt", "vtt", "ass", "lrc"}},
	{Long: "write-thumbnail", Desc: "Write thumbnail image to disk"},
	{Long: "proxy", Desc: "HTTP/HTTPS/SOCKS4/SOCKS5 proxy URL"},
	{Long: "impersonate", Desc: "Browser impersonation profile", Values: []string{"chrome", "firefox", "safari"}},
	{Long: "downloader", Desc: "External downloader executable", Values: []string{"aria2c", "curl", "wget", "ffmpeg"}},
	{Long: "retries", Desc: "Number of HTTP retries"},
	{Long: "extractor-clients", Desc: "YouTube InnerTube clients", Values: []string{"ios", "android", "tv", "web", "mweb"}},
	{Short: "o", Desc: "Output filename template"},
	{Short: "P", Desc: "Target directory for downloaded files"},
	{Short: "q", Desc: "Activate quiet mode"},
	{Short: "i", Desc: "Ignore download and postprocessing errors"},
	{Short: "s", Desc: "Simulate without downloading"},
	{Short: "w", Desc: "Do not overwrite existing files"},
	{Short: "I", Desc: "Print video info only"},
	{Short: "F", Desc: "List available formats"},
	{Short: "j", Desc: "Dump JSON info_dict"},
	{Short: "U", Desc: "Check for godl updates"},
	{Short: "x", Desc: "Extract audio only"},
	{Short: "k", Desc: "Keep intermediate video/audio files"},
	{Short: "a", Desc: "Batch file containing URLs to download"},
	{Short: "r", Desc: "Maximum download rate (e.g. 2M, 500K)"},
	{Short: "N", Desc: "Number of concurrent fragment downloads"},
}

// GenerateCompletion генерирует скрипт автодополнения для bash, zsh или fish.
func GenerateCompletion(shell string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(shell)) {
	case "bash":
		return generateBashCompletion(), nil
	case "zsh":
		return generateZshCompletion(), nil
	case "fish":
		return generateFishCompletion(), nil
	default:
		return "", fmt.Errorf("неподдерживаемая оболочка %q (доступны: bash, zsh, fish)", shell)
	}
}

func allCompletionFlags() []CompletionFlag {
	out := make([]CompletionFlag, 0, len(CompletionFlags)+len(READMEFlags))
	seen := map[string]bool{}
	for _, f := range CompletionFlags {
		out = append(out, f)
		if f.Long != "" {
			seen[f.Long] = true
		}
		if f.Short != "" {
			seen[f.Short] = true
		}
	}
	for _, sp := range READMEFlags {
		if seen[sp.Name] {
			continue
		}
		seen[sp.Name] = true
		if len(sp.Name) > 1 {
			out = append(out, CompletionFlag{Long: sp.Name, Desc: sp.Desc})
		} else {
			out = append(out, CompletionFlag{Short: sp.Name, Desc: sp.Desc})
		}
	}
	return out
}

func generateBashCompletion() string {
	var allOpts []string
	var valueCases strings.Builder

	for _, f := range allCompletionFlags() {
		if f.Long != "" {
			allOpts = append(allOpts, "--"+f.Long)
		}
		if f.Short != "" {
			allOpts = append(allOpts, "-"+f.Short)
		}
		if len(f.Values) > 0 && f.Long != "" {
			fmt.Fprintf(&valueCases, "        --%s)\n            COMPREPLY=( $(compgen -W \"%s\" -- \"${cur}\") )\n            return 0\n            ;;\n",
				f.Long, strings.Join(f.Values, " "))
		}
	}

	return fmt.Sprintf(`# bash completion for godl (generated by godl --completion bash)
_godl_completions() {
    local cur prev opts
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"

    case "${prev}" in
%s    esac

    opts="%s"
    if [[ "${cur}" == -* ]]; then
        COMPREPLY=( $(compgen -W "${opts}" -- "${cur}") )
        return 0
    fi
}
complete -F _godl_completions godl
`, valueCases.String(), strings.Join(allOpts, " "))
}

func generateZshCompletion() string {
	var sb strings.Builder
	sb.WriteString("#compdef godl\n")
	sb.WriteString("# zsh completion for godl (generated by godl --completion zsh)\n\n")
	sb.WriteString("_godl() {\n")
	sb.WriteString("    _arguments -s \\\n")
	for _, f := range allCompletionFlags() {
		desc := strings.ReplaceAll(f.Desc, "'", "'\\''")
		spec := ""
		if f.Long != "" {
			spec = "--" + f.Long
		} else if f.Short != "" {
			spec = "-" + f.Short
		}
		if spec == "" {
			continue
		}
		if len(f.Values) > 0 {
			fmt.Fprintf(&sb, "        '%s[%s]:value:(%s)' \\\n", spec, desc, strings.Join(f.Values, " "))
		} else {
			fmt.Fprintf(&sb, "        '%s[%s]' \\\n", spec, desc)
		}
	}
	sb.WriteString("        '*:url:_urls'\n")
	sb.WriteString("}\n\n_godl \"$@\"\n")
	return sb.String()
}

func generateFishCompletion() string {
	var sb strings.Builder
	sb.WriteString("# fish completion for godl (generated by godl --completion fish)\n")
	for _, f := range allCompletionFlags() {
		desc := strings.ReplaceAll(f.Desc, "'", "\\'")
		sb.WriteString("complete -c godl")
		if f.Short != "" {
			fmt.Fprintf(&sb, " -s %s", f.Short)
		}
		if f.Long != "" {
			fmt.Fprintf(&sb, " -l %s", f.Long)
		}
		if len(f.Values) > 0 {
			fmt.Fprintf(&sb, " -xa '%s'", strings.Join(f.Values, " "))
		}
		fmt.Fprintf(&sb, " -d '%s'\n", desc)
	}
	return sb.String()
}
