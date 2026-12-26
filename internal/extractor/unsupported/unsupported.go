// Package unsupported — 1-to-1 реализация yt_dlp/extractor/unsupported.py:
// UnsupportedInfoExtractor, KnownDRMIE, KnownPiracyIE, KnownLiabilityIE.
package unsupported

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/godl/godl/internal/extractor"
	"github.com/godl/godl/internal/model"
)

func init() {
	extractor.Register(&KnownDRMIE{})
	extractor.Register(&KnownPiracyIE{})
	extractor.Register(&KnownLiabilityIE{})
}

// LF — разделитель строк в диагностических сообщениях (1-to-1 с unsupported.py).
const LF = "\n       "

// KnownDRMURLs — точный список регулярных выражений из yt_dlp/extractor/unsupported.py KnownDRMIE.URLS.
var KnownDRMURLs = []string{
	`play\.hbomax\.com`,
	`channel(?:4|5)\.com`,
	`peacocktv\.com`,
	`(?:[\w.]+\.)?disneyplus\.com`,
	`open\.spotify\.com`,
	`tvnz\.co\.nz`,
	`oneplus\.ch`,
	`artstation\.com/learning/courses`,
	`philo\.com`,
	`(?:[\w.]+\.)?mech-plus\.com`,
	`aha\.video`,
	`mubi\.com`,
	`vootkids\.com`,
	`nowtv\.it/watch`,
	`tv\.apple\.com`,
	`primevideo\.com`,
	`hulu\.com`,
	`resource\.inkryptvideos\.com`,
	`joyn\.de`,
	`amazon\.(?:\w{2}\.)?\w+/gp/video`,
	`music\.amazon\.(?:\w{2}\.)?\w+`,
	`(?:watch|front)\.njpwworld\.com`,
	`qub\.ca/vrai`,
	`(?:beta\.)?crunchyroll\.com`,
	`viki\.com`,
	`deezer\.com`,
	`b-ch\.com`,
	`ctv\.ca`,
	`noovo\.ca`,
	`tsn\.ca`,
	`paramountplus\.com`,
	`(?:m\.)?(?:sony)?crackle\.com`,
	`cw(?:tv(?:pr)?|seed)\.com`,
	`6play\.fr`,
	`rtlplay\.be`,
	`play\.rtl\.hr`,
	`rtlmost\.hu`,
	`plus\.rtl\.de`,
	`mediasetinfinity\.es`,
	`tv\.rakuten\.co\.jp`,
	`watch\.telusoriginals\.com`,
	`video\.unext\.jp`,
	`www\.web\.nhk`,
	`fod\.fujitv\.co\.jp`,
	`zee5\.com`,
}

// KnownPiracyURLs — точный список регулярных выражений из yt_dlp/extractor/unsupported.py KnownPiracyIE.URLS.
var KnownPiracyURLs = []string{
	`dood\.(?:to|watch|so|pm|wf|re)`,
	`viewsb\.com`,
	`filemoon\.sx`,
	`hentai\.animestigma\.com`,
	`thisav\.com`,
	`gounlimited\.to`,
	`highstream\.tv`,
	`uqload\.com`,
	`vedbam\.xyz`,
	`vadbam\.net`,
	`vidlo\.us`,
	`wolfstream\.tv`,
	`xvideosharing\.com`,
	`(?:\w+\.)?viidshar\.com`,
	`sxyprn\.com`,
	`jable\.tv`,
	`91porn\.com`,
	`einthusan\.(?:tv|com|ca)`,
	`yourupload\.com`,
	`xanimu\.com`,
	`musicdex\.org`,
	`duboku\.io`,
	`gofile\.io`,
}

// KnownLiabilityURLs — точный список регулярных выражений из yt_dlp/extractor/unsupported.py KnownLiabilityIE.URLS.
var KnownLiabilityURLs = []string{
	`motherless\.\w+`,
	`suno\.com`,
	`udio\.com`,
}

var (
	reKnownDRM       = buildUnsupportedRegex(KnownDRMURLs)
	reKnownPiracy    = buildUnsupportedRegex(KnownPiracyURLs)
	reKnownLiability = buildUnsupportedRegex(KnownLiabilityURLs)
)

func buildUnsupportedRegex(patterns []string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)^https?://(?:www\.)?(?:` + strings.Join(patterns, "|") + `)`)
}

// UnsupportedInfoExtractor — базовый тип для неподдерживаемых сайтов (DRM/Piracy/Liability).
type UnsupportedInfoExtractor struct {
	IEName string
	Regex  *regexp.Regexp
	Reason string
}

func (u *UnsupportedInfoExtractor) Name() string { return u.IEName }
func (u *UnsupportedInfoExtractor) Match(raw *url.URL) bool {
	if u.Regex == nil || raw == nil {
		return false
	}
	return u.Regex.MatchString(raw.String())
}

// KnownDRMIE — 1-to-1 аналог KnownDRMIE из yt_dlp/extractor/unsupported.py.
type KnownDRMIE struct{}

func (*KnownDRMIE) Name() string { return "DRM" }
func (*KnownDRMIE) Match(u *url.URL) bool {
	if u == nil {
		return false
	}
	s := u.String()
	// В оригинале plus.rtl.de исключает /podcast/.
	if strings.Contains(strings.ToLower(s), "plus.rtl.de/podcast/") {
		return false
	}
	return reKnownDRM.MatchString(s)
}
func (*KnownDRMIE) Extract(_ context.Context, _ *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	return nil, errors.New("The requested site is known to use DRM protection. It will NOT be supported." + LF +
		"Please DO NOT open an issue, unless you have evidence that the video is not DRM protected")
}

// KnownPiracyIE — 1-to-1 аналог KnownPiracyIE из yt_dlp/extractor/unsupported.py.
type KnownPiracyIE struct{}

func (*KnownPiracyIE) Name() string        { return "Piracy" }
func (*KnownPiracyIE) Match(u *url.URL) bool { return u != nil && reKnownPiracy.MatchString(u.String()) }
func (*KnownPiracyIE) Extract(_ context.Context, _ *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	return nil, errors.New("This website is no longer supported since it has been determined to be primarily used for piracy." + LF +
		"DO NOT open issues for it")
}

// KnownLiabilityIE — 1-to-1 аналог KnownLiabilityIE из yt_dlp/extractor/unsupported.py.
type KnownLiabilityIE struct{}

func (*KnownLiabilityIE) Name() string { return "Liability" }
func (*KnownLiabilityIE) Match(u *url.URL) bool {
	return u != nil && reKnownLiability.MatchString(u.String())
}
func (*KnownLiabilityIE) Extract(_ context.Context, _ *url.URL, _ *extractor.Options) (*model.VideoInfo, error) {
	return nil, errors.New("This website is not supported and will not be supported." + LF +
		"DO NOT open issues for it")
}
