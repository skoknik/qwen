// Package cli — разбор аргументов и основной конвейер godl (1-to-1 аналог yt_dlp/YoutubeDL.py + options.py).
package cli

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/godl/godl/internal/cache"
	"github.com/godl/godl/internal/cookies"
	"github.com/godl/godl/internal/downloader"
	"github.com/godl/godl/internal/extractor"
	_ "github.com/godl/godl/internal/extractor/abc"
	_ "github.com/godl/godl/internal/extractor/abcnews"
	_ "github.com/godl/godl/internal/extractor/abcotvs"
	_ "github.com/godl/godl/internal/extractor/abematv"
	_ "github.com/godl/godl/internal/extractor/academicearth"
	_ "github.com/godl/godl/internal/extractor/acast"
	_ "github.com/godl/godl/internal/extractor/acfun"
	_ "github.com/godl/godl/internal/extractor/adn"
	_ "github.com/godl/godl/internal/extractor/adobeconnect"
	_ "github.com/godl/godl/internal/extractor/adobepass"
	_ "github.com/godl/godl/internal/extractor/adobetv"
	_ "github.com/godl/godl/internal/extractor/adultswim"
	_ "github.com/godl/godl/internal/extractor/aenetworks"
	_ "github.com/godl/godl/internal/extractor/aeonco"
	_ "github.com/godl/godl/internal/extractor/afreecatv"
	_ "github.com/godl/godl/internal/extractor/agalega"
	_ "github.com/godl/godl/internal/extractor/agora"
	_ "github.com/godl/godl/internal/extractor/aitube"
	_ "github.com/godl/godl/internal/extractor/alibaba"
	_ "github.com/godl/godl/internal/extractor/aliexpress"
	_ "github.com/godl/godl/internal/extractor/aljazeera"
	_ "github.com/godl/godl/internal/extractor/allocine"
	_ "github.com/godl/godl/internal/extractor/allstar"
	_ "github.com/godl/godl/internal/extractor/alphaporno"
	_ "github.com/godl/godl/internal/extractor/altcensored"
	_ "github.com/godl/godl/internal/extractor/alura"
	_ "github.com/godl/godl/internal/extractor/amadeustv"
	_ "github.com/godl/godl/internal/extractor/amara"
	_ "github.com/godl/godl/internal/extractor/amazon"
	_ "github.com/godl/godl/internal/extractor/amazonminitv"
	_ "github.com/godl/godl/internal/extractor/amcnetworks"
	_ "github.com/godl/godl/internal/extractor/americastestkitchen"
	_ "github.com/godl/godl/internal/extractor/amp"
	_ "github.com/godl/godl/internal/extractor/angel"
	_ "github.com/godl/godl/internal/extractor/antenna"
	_ "github.com/godl/godl/internal/extractor/anvato"
	_ "github.com/godl/godl/internal/extractor/aol"
	_ "github.com/godl/godl/internal/extractor/apa"
	_ "github.com/godl/godl/internal/extractor/aparat"
	_ "github.com/godl/godl/internal/extractor/appleconnect"
	_ "github.com/godl/godl/internal/extractor/applepodcasts"
	_ "github.com/godl/godl/internal/extractor/archiveorg"
	_ "github.com/godl/godl/internal/extractor/arcpublishing"
	_ "github.com/godl/godl/internal/extractor/ard"
	_ "github.com/godl/godl/internal/extractor/arnes"
	_ "github.com/godl/godl/internal/extractor/art19"
	_ "github.com/godl/godl/internal/extractor/arte"
	_ "github.com/godl/godl/internal/extractor/asobichannel"
	_ "github.com/godl/godl/internal/extractor/asobistage"
	_ "github.com/godl/godl/internal/extractor/atresplayer"
	_ "github.com/godl/godl/internal/extractor/atscaleconf"
	_ "github.com/godl/godl/internal/extractor/audimedia"
	_ "github.com/godl/godl/internal/extractor/audioboom"
	_ "github.com/godl/godl/internal/extractor/audiodraft"
	_ "github.com/godl/godl/internal/extractor/audiomack"
	_ "github.com/godl/godl/internal/extractor/audius"
	_ "github.com/godl/godl/internal/extractor/aws"
	_ "github.com/godl/godl/internal/extractor/azmedien"
	_ "github.com/godl/godl/internal/extractor/baidu"
	_ "github.com/godl/godl/internal/extractor/banbye"
	_ "github.com/godl/godl/internal/extractor/bandcamp"
	_ "github.com/godl/godl/internal/extractor/bandlab"
	_ "github.com/godl/godl/internal/extractor/bannedvideo"
	_ "github.com/godl/godl/internal/extractor/bbc"
	_ "github.com/godl/godl/internal/extractor/beacon"
	_ "github.com/godl/godl/internal/extractor/beatport"
	_ "github.com/godl/godl/internal/extractor/beeg"
	_ "github.com/godl/godl/internal/extractor/behindkink"
	_ "github.com/godl/godl/internal/extractor/berufetv"
	_ "github.com/godl/godl/internal/extractor/bet"
	_ "github.com/godl/godl/internal/extractor/bfi"
	_ "github.com/godl/godl/internal/extractor/bfmtv"
	_ "github.com/godl/godl/internal/extractor/bibeltv"
	_ "github.com/godl/godl/internal/extractor/bigo"
	_ "github.com/godl/godl/internal/extractor/bild"
	_ "github.com/godl/godl/internal/extractor/bilibili"
	_ "github.com/godl/godl/internal/extractor/biobiochiletv"
	_ "github.com/godl/godl/internal/extractor/bitchute"
	_ "github.com/godl/godl/internal/extractor/bitmovin"
	_ "github.com/godl/godl/internal/extractor/blackboardcollaborate"
	_ "github.com/godl/godl/internal/extractor/bleacherreport"
	_ "github.com/godl/godl/internal/extractor/blerp"
	_ "github.com/godl/godl/internal/extractor/blogger"
	_ "github.com/godl/godl/internal/extractor/bloomberg"
	_ "github.com/godl/godl/internal/extractor/bluesky"
	_ "github.com/godl/godl/internal/extractor/bongacams"
	_ "github.com/godl/godl/internal/extractor/boosty"
	_ "github.com/godl/godl/internal/extractor/bostonglobe"
	_ "github.com/godl/godl/internal/extractor/box"
	_ "github.com/godl/godl/internal/extractor/boxcast"
	_ "github.com/godl/godl/internal/extractor/bpb"
	_ "github.com/godl/godl/internal/extractor/br"
	_ "github.com/godl/godl/internal/extractor/brainpop"
	_ "github.com/godl/godl/internal/extractor/breitbart"
	_ "github.com/godl/godl/internal/extractor/brightcove"
	_ "github.com/godl/godl/internal/extractor/brilliantpala"
	_ "github.com/godl/godl/internal/extractor/btvplus"
	_ "github.com/godl/godl/internal/extractor/bundesliga"
	_ "github.com/godl/godl/internal/extractor/bundestag"
	_ "github.com/godl/godl/internal/extractor/bunnycdn"
	_ "github.com/godl/godl/internal/extractor/businessinsider"
	_ "github.com/godl/godl/internal/extractor/buzzfeed"
	_ "github.com/godl/godl/internal/extractor/byutv"
	_ "github.com/godl/godl/internal/extractor/c56"
	_ "github.com/godl/godl/internal/extractor/caltrans"
	_ "github.com/godl/godl/internal/extractor/cam4"
	_ "github.com/godl/godl/internal/extractor/camfm"
	_ "github.com/godl/godl/internal/extractor/cammodels"
	_ "github.com/godl/godl/internal/extractor/camsoda"
	_ "github.com/godl/godl/internal/extractor/camtasia"
	_ "github.com/godl/godl/internal/extractor/canal1"
	_ "github.com/godl/godl/internal/extractor/canalalpha"
	_ "github.com/godl/godl/internal/extractor/canalc2"
	_ "github.com/godl/godl/internal/extractor/canalplus"
	_ "github.com/godl/godl/internal/extractor/canalsurmas"
	_ "github.com/godl/godl/internal/extractor/caracoltv"
	_ "github.com/godl/godl/internal/extractor/cbc"
	_ "github.com/godl/godl/internal/extractor/cbs"
	_ "github.com/godl/godl/internal/extractor/cbsnews"
	_ "github.com/godl/godl/internal/extractor/cbssports"
	_ "github.com/godl/godl/internal/extractor/ccc"
	_ "github.com/godl/godl/internal/extractor/ccma"
	_ "github.com/godl/godl/internal/extractor/cctv"
	_ "github.com/godl/godl/internal/extractor/cda"
	_ "github.com/godl/godl/internal/extractor/cellebrite"
	_ "github.com/godl/godl/internal/extractor/ceskatelevize"
	_ "github.com/godl/godl/internal/extractor/cgtn"
	_ "github.com/godl/godl/internal/extractor/charlierose"
	_ "github.com/godl/godl/internal/extractor/chaturbate"
	_ "github.com/godl/godl/internal/extractor/chilloutzone"
	_ "github.com/godl/godl/internal/extractor/chzzk"
	_ "github.com/godl/godl/internal/extractor/cinemax"
	_ "github.com/godl/godl/internal/extractor/cinetecamilano"
	_ "github.com/godl/godl/internal/extractor/cineverse"
	_ "github.com/godl/godl/internal/extractor/ciscolive"
	_ "github.com/godl/godl/internal/extractor/ciscowebex"
	_ "github.com/godl/godl/internal/extractor/cjsw"
	_ "github.com/godl/godl/internal/extractor/clipchamp"
	_ "github.com/godl/godl/internal/extractor/cliprs"
	_ "github.com/godl/godl/internal/extractor/closertotruth"
	_ "github.com/godl/godl/internal/extractor/cloudflarestream"
	_ "github.com/godl/godl/internal/extractor/cloudycdn"
	_ "github.com/godl/godl/internal/extractor/clubic"
	_ "github.com/godl/godl/internal/extractor/clyp"
	_ "github.com/godl/godl/internal/extractor/cnbc"
	_ "github.com/godl/godl/internal/extractor/cnn"
	_ "github.com/godl/godl/internal/extractor/comedycentral"
	_ "github.com/godl/godl/internal/extractor/condenast"
	_ "github.com/godl/godl/internal/extractor/corus"
	_ "github.com/godl/godl/internal/extractor/coub"
	_ "github.com/godl/godl/internal/extractor/cozytv"
	_ "github.com/godl/godl/internal/extractor/cpac"
	_ "github.com/godl/godl/internal/extractor/cracked"
	_ "github.com/godl/godl/internal/extractor/craftsy"
	_ "github.com/godl/godl/internal/extractor/croatianfilm"
	_ "github.com/godl/godl/internal/extractor/crooksandliars"
	_ "github.com/godl/godl/internal/extractor/crowdbunker"
	_ "github.com/godl/godl/internal/extractor/crtvg"
	_ "github.com/godl/godl/internal/extractor/cspan"
	_ "github.com/godl/godl/internal/extractor/ctsnews"
	_ "github.com/godl/godl/internal/extractor/ctvnews"
	_ "github.com/godl/godl/internal/extractor/cultureunplugged"
	_ "github.com/godl/godl/internal/extractor/curiositystream"
	_ "github.com/godl/godl/internal/extractor/cybrary"
	_ "github.com/godl/godl/internal/extractor/dacast"
	_ "github.com/godl/godl/internal/extractor/dailymail"
	_ "github.com/godl/godl/internal/extractor/dailymotion"
	_ "github.com/godl/godl/internal/extractor/dailywire"
	_ "github.com/godl/godl/internal/extractor/damtomo"
	_ "github.com/godl/godl/internal/extractor/dangalplay"
	_ "github.com/godl/godl/internal/extractor/daum"
	_ "github.com/godl/godl/internal/extractor/daystar"
	_ "github.com/godl/godl/internal/extractor/dbtv"
	_ "github.com/godl/godl/internal/extractor/dctp"
	_ "github.com/godl/godl/internal/extractor/democracynow"
	_ "github.com/godl/godl/internal/extractor/detik"
	_ "github.com/godl/godl/internal/extractor/deuxm"
	_ "github.com/godl/godl/internal/extractor/dfb"
	_ "github.com/godl/godl/internal/extractor/dhm"
	_ "github.com/godl/godl/internal/extractor/digitalconcerthall"
	_ "github.com/godl/godl/internal/extractor/digiteka"
	_ "github.com/godl/godl/internal/extractor/digiview"
	_ "github.com/godl/godl/internal/extractor/discogs"
	_ "github.com/godl/godl/internal/extractor/disney"
	_ "github.com/godl/godl/internal/extractor/dispeak"
	_ "github.com/godl/godl/internal/extractor/dlf"
	_ "github.com/godl/godl/internal/extractor/dlive"
	_ "github.com/godl/godl/internal/extractor/douyutv"
	_ "github.com/godl/godl/internal/extractor/dplay"
	_ "github.com/godl/godl/internal/extractor/drbonanza"
	_ "github.com/godl/godl/internal/extractor/dreisat"
	_ "github.com/godl/godl/internal/extractor/dropbox"
	_ "github.com/godl/godl/internal/extractor/dropout"
	_ "github.com/godl/godl/internal/extractor/drtalks"
	_ "github.com/godl/godl/internal/extractor/drtuber"
	_ "github.com/godl/godl/internal/extractor/drtv"
	_ "github.com/godl/godl/internal/extractor/dtube"
	_ "github.com/godl/godl/internal/extractor/dumpert"
	_ "github.com/godl/godl/internal/extractor/duoplay"
	_ "github.com/godl/godl/internal/extractor/dvtv"
	_ "github.com/godl/godl/internal/extractor/dw"
	_ "github.com/godl/godl/internal/extractor/ebaumsworld"
	_ "github.com/godl/godl/internal/extractor/ebay"
	_ "github.com/godl/godl/internal/extractor/egghead"
	_ "github.com/godl/godl/internal/extractor/eggs"
	_ "github.com/godl/godl/internal/extractor/elementorembed"
	_ "github.com/godl/godl/internal/extractor/elonet"
	_ "github.com/godl/godl/internal/extractor/elpais"
	_ "github.com/godl/godl/internal/extractor/eltrecetv"
	_ "github.com/godl/godl/internal/extractor/embedly"
	_ "github.com/godl/godl/internal/extractor/epicon"
	_ "github.com/godl/godl/internal/extractor/epidemicsound"
	_ "github.com/godl/godl/internal/extractor/eplus"
	_ "github.com/godl/godl/internal/extractor/epoch"
	_ "github.com/godl/godl/internal/extractor/eporner"
	_ "github.com/godl/godl/internal/extractor/erocast"
	_ "github.com/godl/godl/internal/extractor/eroprofile"
	_ "github.com/godl/godl/internal/extractor/err"
	_ "github.com/godl/godl/internal/extractor/ertgr"
	_ "github.com/godl/godl/internal/extractor/espn"
	_ "github.com/godl/godl/internal/extractor/ettutv"
	_ "github.com/godl/godl/internal/extractor/europa"
	_ "github.com/godl/godl/internal/extractor/europeantour"
	_ "github.com/godl/godl/internal/extractor/eurosport"
	_ "github.com/godl/godl/internal/extractor/euscreen"
	_ "github.com/godl/godl/internal/extractor/expressen"
	_ "github.com/godl/godl/internal/extractor/facebook"
	_ "github.com/godl/godl/internal/extractor/fancode"
	_ "github.com/godl/godl/internal/extractor/fathom"
	_ "github.com/godl/godl/internal/extractor/faulio"
	_ "github.com/godl/godl/internal/extractor/faz"
	_ "github.com/godl/godl/internal/extractor/fc2"
	_ "github.com/godl/godl/internal/extractor/fczenit"
	_ "github.com/godl/godl/internal/extractor/fifa"
	_ "github.com/godl/godl/internal/extractor/filmarchiv"
	_ "github.com/godl/godl/internal/extractor/filmon"
	_ "github.com/godl/godl/internal/extractor/filmweb"
	_ "github.com/godl/godl/internal/extractor/firsttv"
	_ "github.com/godl/godl/internal/extractor/fivetv"
	_ "github.com/godl/godl/internal/extractor/flextv"
	_ "github.com/godl/godl/internal/extractor/flickr"
	_ "github.com/godl/godl/internal/extractor/floatplane"
	_ "github.com/godl/godl/internal/extractor/folketinget"
	_ "github.com/godl/godl/internal/extractor/footyroom"
	_ "github.com/godl/godl/internal/extractor/formula1"
	_ "github.com/godl/godl/internal/extractor/fourtube"
	_ "github.com/godl/godl/internal/extractor/fox"
	_ "github.com/godl/godl/internal/extractor/fox9"
	_ "github.com/godl/godl/internal/extractor/foxnews"
	_ "github.com/godl/godl/internal/extractor/foxsports"
	_ "github.com/godl/godl/internal/extractor/fptplay"
	_ "github.com/godl/godl/internal/extractor/francaisfacile"
	_ "github.com/godl/godl/internal/extractor/francetv"
	_ "github.com/godl/godl/internal/extractor/freesound"
	_ "github.com/godl/godl/internal/extractor/freespeech"
	_ "github.com/godl/godl/internal/extractor/freetv"
	_ "github.com/godl/godl/internal/extractor/frontendmasters"
	_ "github.com/godl/godl/internal/extractor/frontro"
	_ "github.com/godl/godl/internal/extractor/funk"
	_ "github.com/godl/godl/internal/extractor/funker530"
	_ "github.com/godl/godl/internal/extractor/fuyintv"
	_ "github.com/godl/godl/internal/extractor/gab"
	_ "github.com/godl/godl/internal/extractor/gaia"
	_ "github.com/godl/godl/internal/extractor/gamedevtv"
	_ "github.com/godl/godl/internal/extractor/gamejolt"
	_ "github.com/godl/godl/internal/extractor/gamespot"
	_ "github.com/godl/godl/internal/extractor/gamestar"
	_ "github.com/godl/godl/internal/extractor/gaskrank"
	_ "github.com/godl/godl/internal/extractor/gazeta"
	_ "github.com/godl/godl/internal/extractor/gbnews"
	_ "github.com/godl/godl/internal/extractor/gdcvault"
	_ "github.com/godl/godl/internal/extractor/gedidigital"
	"github.com/godl/godl/internal/extractor/generic"
	_ "github.com/godl/godl/internal/extractor/genericembeds"
	_ "github.com/godl/godl/internal/extractor/genius"
	_ "github.com/godl/godl/internal/extractor/germanupa"
	_ "github.com/godl/godl/internal/extractor/getcourseru"
	_ "github.com/godl/godl/internal/extractor/gettr"
	_ "github.com/godl/godl/internal/extractor/giantbomb"
	_ "github.com/godl/godl/internal/extractor/glide"
	_ "github.com/godl/godl/internal/extractor/globalplayer"
	_ "github.com/godl/godl/internal/extractor/globo"
	_ "github.com/godl/godl/internal/extractor/glomex"
	_ "github.com/godl/godl/internal/extractor/gmanetwork"
	_ "github.com/godl/godl/internal/extractor/go"
	_ "github.com/godl/godl/internal/extractor/godresource"
	_ "github.com/godl/godl/internal/extractor/godtube"
	_ "github.com/godl/godl/internal/extractor/golem"
	_ "github.com/godl/godl/internal/extractor/goodgame"
	_ "github.com/godl/godl/internal/extractor/googledrive"
	_ "github.com/godl/godl/internal/extractor/googlesearch"
	_ "github.com/godl/godl/internal/extractor/goplay"
	_ "github.com/godl/godl/internal/extractor/gopro"
	_ "github.com/godl/godl/internal/extractor/gotostage"
	_ "github.com/godl/godl/internal/extractor/graspop"
	_ "github.com/godl/godl/internal/extractor/gronkh"
	_ "github.com/godl/godl/internal/extractor/groupon"
	_ "github.com/godl/godl/internal/extractor/harpodeon"
	_ "github.com/godl/godl/internal/extractor/hbo"
	_ "github.com/godl/godl/internal/extractor/hearthisat"
	_ "github.com/godl/godl/internal/extractor/heise"
	_ "github.com/godl/godl/internal/extractor/hellporno"
	_ "github.com/godl/godl/internal/extractor/hgtv"
	_ "github.com/godl/godl/internal/extractor/hidive"
	_ "github.com/godl/godl/internal/extractor/historicfilms"
	_ "github.com/godl/godl/internal/extractor/hitrecord"
	_ "github.com/godl/godl/internal/extractor/hollywoodreporter"
	_ "github.com/godl/godl/internal/extractor/holodex"
	_ "github.com/godl/godl/internal/extractor/hotnewhiphop"
	_ "github.com/godl/godl/internal/extractor/hotstar"
	_ "github.com/godl/godl/internal/extractor/hrefli"
	_ "github.com/godl/godl/internal/extractor/hrfensehen"
	_ "github.com/godl/godl/internal/extractor/hrti"
	_ "github.com/godl/godl/internal/extractor/hse"
	_ "github.com/godl/godl/internal/extractor/huajiao"
	_ "github.com/godl/godl/internal/extractor/huffpost"
	_ "github.com/godl/godl/internal/extractor/hungama"
	_ "github.com/godl/godl/internal/extractor/huya"
	_ "github.com/godl/godl/internal/extractor/hypem"
	_ "github.com/godl/godl/internal/extractor/hypergryph"
	_ "github.com/godl/godl/internal/extractor/hytale"
	_ "github.com/godl/godl/internal/extractor/icareus"
	_ "github.com/godl/godl/internal/extractor/ichinanalive"
	_ "github.com/godl/godl/internal/extractor/idagio"
	_ "github.com/godl/godl/internal/extractor/ign"
	_ "github.com/godl/godl/internal/extractor/iheart"
	_ "github.com/godl/godl/internal/extractor/ilpost"
	_ "github.com/godl/godl/internal/extractor/iltalehti"
	_ "github.com/godl/godl/internal/extractor/imdb"
	_ "github.com/godl/godl/internal/extractor/imggaming"
	_ "github.com/godl/godl/internal/extractor/imgur"
	_ "github.com/godl/godl/internal/extractor/ina"
	_ "github.com/godl/godl/internal/extractor/inc"
	_ "github.com/godl/godl/internal/extractor/indavideo"
	_ "github.com/godl/godl/internal/extractor/infoq"
	_ "github.com/godl/godl/internal/extractor/instagram"
	_ "github.com/godl/godl/internal/extractor/internazionale"
	_ "github.com/godl/godl/internal/extractor/iprima"
	_ "github.com/godl/godl/internal/extractor/iqiyi"
	_ "github.com/godl/godl/internal/extractor/islamchannel"
	_ "github.com/godl/godl/internal/extractor/israelnationalnews"
	_ "github.com/godl/godl/internal/extractor/itprotv"
	_ "github.com/godl/godl/internal/extractor/itv"
	_ "github.com/godl/godl/internal/extractor/ivi"
	_ "github.com/godl/godl/internal/extractor/ivideon"
	_ "github.com/godl/godl/internal/extractor/ivoox"
	_ "github.com/godl/godl/internal/extractor/iwara"
	_ "github.com/godl/godl/internal/extractor/ixigua"
	_ "github.com/godl/godl/internal/extractor/jamendo"
	_ "github.com/godl/godl/internal/extractor/japandiet"
	_ "github.com/godl/godl/internal/extractor/jeuxvideo"
	_ "github.com/godl/godl/internal/extractor/jiosaavn"
	_ "github.com/godl/godl/internal/extractor/jixie"
	_ "github.com/godl/godl/internal/extractor/joj"
	_ "github.com/godl/godl/internal/extractor/jove"
	_ "github.com/godl/godl/internal/extractor/jstream"
	_ "github.com/godl/godl/internal/extractor/jtbc"
	_ "github.com/godl/godl/internal/extractor/jwplatform"
	_ "github.com/godl/godl/internal/extractor/kakao"
	_ "github.com/godl/godl/internal/extractor/kaltura"
	_ "github.com/godl/godl/internal/extractor/kankanews"
	_ "github.com/godl/godl/internal/extractor/karaoketv"
	_ "github.com/godl/godl/internal/extractor/kelbyone"
	_ "github.com/godl/godl/internal/extractor/kenh14"
	_ "github.com/godl/godl/internal/extractor/khanacademy"
	_ "github.com/godl/godl/internal/extractor/kick"
	_ "github.com/godl/godl/internal/extractor/kicker"
	_ "github.com/godl/godl/internal/extractor/kickstarter"
	_ "github.com/godl/godl/internal/extractor/kika"
	_ "github.com/godl/godl/internal/extractor/kinopoisk"
	_ "github.com/godl/godl/internal/extractor/kommunetv"
	_ "github.com/godl/godl/internal/extractor/kompas"
	_ "github.com/godl/godl/internal/extractor/krasview"
	_ "github.com/godl/godl/internal/extractor/kth"
	_ "github.com/godl/godl/internal/extractor/ku6"
	_ "github.com/godl/godl/internal/extractor/kukululive"
	_ "github.com/godl/godl/internal/extractor/kuwo"
	_ "github.com/godl/godl/internal/extractor/la7"
	_ "github.com/godl/godl/internal/extractor/laracasts"
	_ "github.com/godl/godl/internal/extractor/lastfm"
	_ "github.com/godl/godl/internal/extractor/laxarxames"
	_ "github.com/godl/godl/internal/extractor/lbry"
	_ "github.com/godl/godl/internal/extractor/lci"
	_ "github.com/godl/godl/internal/extractor/lcp"
	_ "github.com/godl/godl/internal/extractor/learningonscreen"
	_ "github.com/godl/godl/internal/extractor/lecture2go"
	_ "github.com/godl/godl/internal/extractor/lecturio"
	_ "github.com/godl/godl/internal/extractor/leeco"
	_ "github.com/godl/godl/internal/extractor/lefigaro"
	_ "github.com/godl/godl/internal/extractor/lego"
	_ "github.com/godl/godl/internal/extractor/lemonde"
	_ "github.com/godl/godl/internal/extractor/lenta"
	_ "github.com/godl/godl/internal/extractor/libraryofcongress"
	_ "github.com/godl/godl/internal/extractor/libsyn"
	_ "github.com/godl/godl/internal/extractor/lifenews"
	_ "github.com/godl/godl/internal/extractor/likee"
	_ "github.com/godl/godl/internal/extractor/linkedin"
	_ "github.com/godl/godl/internal/extractor/liputan6"
	_ "github.com/godl/godl/internal/extractor/listennotes"
	_ "github.com/godl/godl/internal/extractor/litv"
	_ "github.com/godl/godl/internal/extractor/livejournal"
	_ "github.com/godl/godl/internal/extractor/livestreamfails"
	_ "github.com/godl/godl/internal/extractor/lnk"
	_ "github.com/godl/godl/internal/extractor/locipo"
	_ "github.com/godl/godl/internal/extractor/loco"
	_ "github.com/godl/godl/internal/extractor/loom"
	_ "github.com/godl/godl/internal/extractor/lovehomeporn"
	_ "github.com/godl/godl/internal/extractor/lrt"
	_ "github.com/godl/godl/internal/extractor/lsm"
	_ "github.com/godl/godl/internal/extractor/lumni"
	_ "github.com/godl/godl/internal/extractor/maariv"
	_ "github.com/godl/godl/internal/extractor/magellantv"
	_ "github.com/godl/godl/internal/extractor/magentamusik"
	_ "github.com/godl/godl/internal/extractor/mailru"
	_ "github.com/godl/godl/internal/extractor/mainstreaming"
	_ "github.com/godl/godl/internal/extractor/mangomolo"
	_ "github.com/godl/godl/internal/extractor/manyvids"
	_ "github.com/godl/godl/internal/extractor/maoritv"
	_ "github.com/godl/godl/internal/extractor/markiza"
	_ "github.com/godl/godl/internal/extractor/massengeschmacktv"
	_ "github.com/godl/godl/internal/extractor/masters"
	_ "github.com/godl/godl/internal/extractor/matchitv"
	_ "github.com/godl/godl/internal/extractor/matchtv"
	_ "github.com/godl/godl/internal/extractor/mave"
	_ "github.com/godl/godl/internal/extractor/mbn"
	_ "github.com/godl/godl/internal/extractor/mdr"
	_ "github.com/godl/godl/internal/extractor/medaltv"
	_ "github.com/godl/godl/internal/extractor/mediaite"
	_ "github.com/godl/godl/internal/extractor/mediaklikk"
	_ "github.com/godl/godl/internal/extractor/medialaan"
	_ "github.com/godl/godl/internal/extractor/mediaset"
	_ "github.com/godl/godl/internal/extractor/mediasite"
	_ "github.com/godl/godl/internal/extractor/mediastream"
	_ "github.com/godl/godl/internal/extractor/mediaworksnz"
	_ "github.com/godl/godl/internal/extractor/medici"
	_ "github.com/godl/godl/internal/extractor/megaphone"
	_ "github.com/godl/godl/internal/extractor/megatvcom"
	_ "github.com/godl/godl/internal/extractor/meipai"
	_ "github.com/godl/godl/internal/extractor/melonvod"
	_ "github.com/godl/godl/internal/extractor/metacritic"
	_ "github.com/godl/godl/internal/extractor/mgtv"
	_ "github.com/godl/godl/internal/extractor/microsoftembed"
	_ "github.com/godl/godl/internal/extractor/minds"
	_ "github.com/godl/godl/internal/extractor/mir24tv"
	_ "github.com/godl/godl/internal/extractor/mirrativ"
	_ "github.com/godl/godl/internal/extractor/mirrorcouk"
	_ "github.com/godl/godl/internal/extractor/mit"
	_ "github.com/godl/godl/internal/extractor/mixch"
	_ "github.com/godl/godl/internal/extractor/mixcloud"
	_ "github.com/godl/godl/internal/extractor/mixlr"
	_ "github.com/godl/godl/internal/extractor/mlb"
	_ "github.com/godl/godl/internal/extractor/mlssoccer"
	_ "github.com/godl/godl/internal/extractor/mocha"
	_ "github.com/godl/godl/internal/extractor/mojevideo"
	_ "github.com/godl/godl/internal/extractor/monstercat"
	_ "github.com/godl/godl/internal/extractor/motorsport"
	_ "github.com/godl/godl/internal/extractor/moviepilot"
	_ "github.com/godl/godl/internal/extractor/movingimage"
	_ "github.com/godl/godl/internal/extractor/msn"
	_ "github.com/godl/godl/internal/extractor/mtv"
	_ "github.com/godl/godl/internal/extractor/muenchentv"
	_ "github.com/godl/godl/internal/extractor/murrtube"
	_ "github.com/godl/godl/internal/extractor/museai"
	_ "github.com/godl/godl/internal/extractor/musescore"
	_ "github.com/godl/godl/internal/extractor/mux"
	_ "github.com/godl/godl/internal/extractor/mx3"
	_ "github.com/godl/godl/internal/extractor/mxplayer"
	_ "github.com/godl/godl/internal/extractor/myspace"
	_ "github.com/godl/godl/internal/extractor/myspass"
	_ "github.com/godl/godl/internal/extractor/myvideoge"
	_ "github.com/godl/godl/internal/extractor/myvidster"
	_ "github.com/godl/godl/internal/extractor/mzaalo"
	_ "github.com/godl/godl/internal/extractor/n1"
	_ "github.com/godl/godl/internal/extractor/nascar"
	_ "github.com/godl/godl/internal/extractor/nate"
	_ "github.com/godl/godl/internal/extractor/nationalgeographic"
	_ "github.com/godl/godl/internal/extractor/naver"
	_ "github.com/godl/godl/internal/extractor/nba"
	_ "github.com/godl/godl/internal/extractor/nbc"
	_ "github.com/godl/godl/internal/extractor/ndr"
	_ "github.com/godl/godl/internal/extractor/ndtv"
	_ "github.com/godl/godl/internal/extractor/nebula"
	_ "github.com/godl/godl/internal/extractor/nekohacker"
	_ "github.com/godl/godl/internal/extractor/nest"
	_ "github.com/godl/godl/internal/extractor/netapp"
	_ "github.com/godl/godl/internal/extractor/neteasemusic"
	_ "github.com/godl/godl/internal/extractor/netzkino"
	_ "github.com/godl/godl/internal/extractor/newgrounds"
	_ "github.com/godl/godl/internal/extractor/newspicks"
	_ "github.com/godl/godl/internal/extractor/newsy"
	_ "github.com/godl/godl/internal/extractor/nexx"
	_ "github.com/godl/godl/internal/extractor/nfb"
	_ "github.com/godl/godl/internal/extractor/nfhsnetwork"
	_ "github.com/godl/godl/internal/extractor/nfl"
	_ "github.com/godl/godl/internal/extractor/nhk"
	_ "github.com/godl/godl/internal/extractor/nhl"
	_ "github.com/godl/godl/internal/extractor/nick"
	_ "github.com/godl/godl/internal/extractor/niconico"
	_ "github.com/godl/godl/internal/extractor/niconicochannelplus"
	_ "github.com/godl/godl/internal/extractor/ninaprotocol"
	_ "github.com/godl/godl/internal/extractor/ninecninemedia"
	_ "github.com/godl/godl/internal/extractor/ninegag"
	_ "github.com/godl/godl/internal/extractor/ninenews"
	_ "github.com/godl/godl/internal/extractor/ninenow"
	_ "github.com/godl/godl/internal/extractor/nintendo"
	_ "github.com/godl/godl/internal/extractor/nitter"
	_ "github.com/godl/godl/internal/extractor/nobelprize"
	_ "github.com/godl/godl/internal/extractor/noice"
	_ "github.com/godl/godl/internal/extractor/nonktube"
	_ "github.com/godl/godl/internal/extractor/noodlemagazine"
	_ "github.com/godl/godl/internal/extractor/nosnl"
	_ "github.com/godl/godl/internal/extractor/nova"
	_ "github.com/godl/godl/internal/extractor/novaplay"
	_ "github.com/godl/godl/internal/extractor/nowcanal"
	_ "github.com/godl/godl/internal/extractor/nowness"
	_ "github.com/godl/godl/internal/extractor/noz"
	_ "github.com/godl/godl/internal/extractor/npo"
	_ "github.com/godl/godl/internal/extractor/npr"
	_ "github.com/godl/godl/internal/extractor/nrk"
	_ "github.com/godl/godl/internal/extractor/nrl"
	_ "github.com/godl/godl/internal/extractor/nts"
	_ "github.com/godl/godl/internal/extractor/ntvcojp"
	_ "github.com/godl/godl/internal/extractor/ntvde"
	_ "github.com/godl/godl/internal/extractor/ntvru"
	_ "github.com/godl/godl/internal/extractor/nubilesporn"
	_ "github.com/godl/godl/internal/extractor/nuevo"
	_ "github.com/godl/godl/internal/extractor/nuvid"
	_ "github.com/godl/godl/internal/extractor/nytimes"
	_ "github.com/godl/godl/internal/extractor/nzherald"
	_ "github.com/godl/godl/internal/extractor/nzonscreen"
	_ "github.com/godl/godl/internal/extractor/nzz"
	_ "github.com/godl/godl/internal/extractor/odkmedia"
	_ "github.com/godl/godl/internal/extractor/odnoklassniki"
	_ "github.com/godl/godl/internal/extractor/oftv"
	_ "github.com/godl/godl/internal/extractor/oktoberfesttv"
	_ "github.com/godl/godl/internal/extractor/olympics"
	_ "github.com/godl/godl/internal/extractor/omnyfm"
	_ "github.com/godl/godl/internal/extractor/on24"
	_ "github.com/godl/godl/internal/extractor/ondemandkorea"
	_ "github.com/godl/godl/internal/extractor/onefootball"
	_ "github.com/godl/godl/internal/extractor/onenewsnz"
	_ "github.com/godl/godl/internal/extractor/oneplace"
	_ "github.com/godl/godl/internal/extractor/onet"
	_ "github.com/godl/godl/internal/extractor/onsen"
	_ "github.com/godl/godl/internal/extractor/opencast"
	_ "github.com/godl/godl/internal/extractor/openload"
	_ "github.com/godl/godl/internal/extractor/openrec"
	_ "github.com/godl/godl/internal/extractor/orf"
	_ "github.com/godl/godl/internal/extractor/outsidetv"
	_ "github.com/godl/godl/internal/extractor/owncloud"
	_ "github.com/godl/godl/internal/extractor/packtpub"
	_ "github.com/godl/godl/internal/extractor/palcomp3"
	_ "github.com/godl/godl/internal/extractor/pandatv"
	_ "github.com/godl/godl/internal/extractor/panopto"
	_ "github.com/godl/godl/internal/extractor/parler"
	_ "github.com/godl/godl/internal/extractor/parlview"
	_ "github.com/godl/godl/internal/extractor/parti"
	_ "github.com/godl/godl/internal/extractor/patreon"
	_ "github.com/godl/godl/internal/extractor/pbs"
	_ "github.com/godl/godl/internal/extractor/pearvideo"
	_ "github.com/godl/godl/internal/extractor/peekvids"
	_ "github.com/godl/godl/internal/extractor/peertube"
	_ "github.com/godl/godl/internal/extractor/peertv"
	_ "github.com/godl/godl/internal/extractor/peloton"
	_ "github.com/godl/godl/internal/extractor/performgroup"
	_ "github.com/godl/godl/internal/extractor/pgatour"
	_ "github.com/godl/godl/internal/extractor/philharmoniedeparis"
	_ "github.com/godl/godl/internal/extractor/phoenix"
	_ "github.com/godl/godl/internal/extractor/photobucket"
	_ "github.com/godl/godl/internal/extractor/pialive"
	_ "github.com/godl/godl/internal/extractor/piapro"
	_ "github.com/godl/godl/internal/extractor/picarto"
	_ "github.com/godl/godl/internal/extractor/piksel"
	_ "github.com/godl/godl/internal/extractor/pinkbike"
	_ "github.com/godl/godl/internal/extractor/pinterest"
	_ "github.com/godl/godl/internal/extractor/platzi"
	_ "github.com/godl/godl/internal/extractor/playerfm"
	_ "github.com/godl/godl/internal/extractor/playsuisse"
	_ "github.com/godl/godl/internal/extractor/playtvak"
	_ "github.com/godl/godl/internal/extractor/pluralsight"
	_ "github.com/godl/godl/internal/extractor/plutotv"
	_ "github.com/godl/godl/internal/extractor/plyr"
	_ "github.com/godl/godl/internal/extractor/podbayfm"
	_ "github.com/godl/godl/internal/extractor/podchaser"
	_ "github.com/godl/godl/internal/extractor/podomatic"
	_ "github.com/godl/godl/internal/extractor/pokergo"
	_ "github.com/godl/godl/internal/extractor/polsatgo"
	_ "github.com/godl/godl/internal/extractor/polskieradio"
	_ "github.com/godl/godl/internal/extractor/popcorntimes"
	_ "github.com/godl/godl/internal/extractor/popcorntv"
	_ "github.com/godl/godl/internal/extractor/pornbox"
	_ "github.com/godl/godl/internal/extractor/pornflip"
	_ "github.com/godl/godl/internal/extractor/pornhub"
	_ "github.com/godl/godl/internal/extractor/pornotube"
	_ "github.com/godl/godl/internal/extractor/pornovoisines"
	_ "github.com/godl/godl/internal/extractor/pornoxo"
	_ "github.com/godl/godl/internal/extractor/pr0gramm"
	_ "github.com/godl/godl/internal/extractor/prankcast"
	_ "github.com/godl/godl/internal/extractor/premiershiprugby"
	_ "github.com/godl/godl/internal/extractor/presstv"
	_ "github.com/godl/godl/internal/extractor/projectveritas"
	_ "github.com/godl/godl/internal/extractor/prx"
	_ "github.com/godl/godl/internal/extractor/puhutv"
	_ "github.com/godl/godl/internal/extractor/pyvideo"
	_ "github.com/godl/godl/internal/extractor/qdance"
	_ "github.com/godl/godl/internal/extractor/qingting"
	_ "github.com/godl/godl/internal/extractor/qqmusic"
	_ "github.com/godl/godl/internal/extractor/r7"
	_ "github.com/godl/godl/internal/extractor/radiko"
	_ "github.com/godl/godl/internal/extractor/radiocanada"
	_ "github.com/godl/godl/internal/extractor/radiode"
	_ "github.com/godl/godl/internal/extractor/radiofrance"
	_ "github.com/godl/godl/internal/extractor/radiojavan"
	_ "github.com/godl/godl/internal/extractor/radiokapital"
	_ "github.com/godl/godl/internal/extractor/radioradicale"
	_ "github.com/godl/godl/internal/extractor/radiozet"
	_ "github.com/godl/godl/internal/extractor/radlive"
	_ "github.com/godl/godl/internal/extractor/rai"
	_ "github.com/godl/godl/internal/extractor/raywenderlich"
	_ "github.com/godl/godl/internal/extractor/rbgtum"
	_ "github.com/godl/godl/internal/extractor/rcs"
	_ "github.com/godl/godl/internal/extractor/rcti"
	_ "github.com/godl/godl/internal/extractor/rds"
	_ "github.com/godl/godl/internal/extractor/redbee"
	_ "github.com/godl/godl/internal/extractor/redbulltv"
	_ "github.com/godl/godl/internal/extractor/reddit"
	_ "github.com/godl/godl/internal/extractor/redgifs"
	_ "github.com/godl/godl/internal/extractor/redtube"
	_ "github.com/godl/godl/internal/extractor/rentv"
	_ "github.com/godl/godl/internal/extractor/restudy"
	_ "github.com/godl/godl/internal/extractor/reuters"
	_ "github.com/godl/godl/internal/extractor/reverbnation"
	_ "github.com/godl/godl/internal/extractor/ridehome"
	_ "github.com/godl/godl/internal/extractor/rinsefm"
	_ "github.com/godl/godl/internal/extractor/rockstargames"
	_ "github.com/godl/godl/internal/extractor/rokfin"
	_ "github.com/godl/godl/internal/extractor/roosterteeth"
	_ "github.com/godl/godl/internal/extractor/rottentomatoes"
	_ "github.com/godl/godl/internal/extractor/roya"
	_ "github.com/godl/godl/internal/extractor/rozhlas"
	_ "github.com/godl/godl/internal/extractor/rte"
	_ "github.com/godl/godl/internal/extractor/rtl2"
	_ "github.com/godl/godl/internal/extractor/rtlnl"
	_ "github.com/godl/godl/internal/extractor/rtnews"
	_ "github.com/godl/godl/internal/extractor/rtp"
	_ "github.com/godl/godl/internal/extractor/rtrfm"
	_ "github.com/godl/godl/internal/extractor/rts"
	_ "github.com/godl/godl/internal/extractor/rtvcplay"
	_ "github.com/godl/godl/internal/extractor/rtve"
	_ "github.com/godl/godl/internal/extractor/rtvs"
	_ "github.com/godl/godl/internal/extractor/rtvslo"
	_ "github.com/godl/godl/internal/extractor/rudovideo"
	_ "github.com/godl/godl/internal/extractor/rule34video"
	_ "github.com/godl/godl/internal/extractor/rumble"
	_ "github.com/godl/godl/internal/extractor/rutube"
	_ "github.com/godl/godl/internal/extractor/ruutu"
	_ "github.com/godl/godl/internal/extractor/ruv"
	_ "github.com/godl/godl/internal/extractor/s4c"
	_ "github.com/godl/godl/internal/extractor/safari"
	_ "github.com/godl/godl/internal/extractor/saitosan"
	_ "github.com/godl/godl/internal/extractor/samplefocus"
	_ "github.com/godl/godl/internal/extractor/sapo"
	_ "github.com/godl/godl/internal/extractor/sauceplus"
	_ "github.com/godl/godl/internal/extractor/sbs"
	_ "github.com/godl/godl/internal/extractor/sbscokr"
	_ "github.com/godl/godl/internal/extractor/screen9"
	_ "github.com/godl/godl/internal/extractor/screencast"
	_ "github.com/godl/godl/internal/extractor/screencastify"
	_ "github.com/godl/godl/internal/extractor/screencastomatic"
	_ "github.com/godl/godl/internal/extractor/screenrec"
	_ "github.com/godl/godl/internal/extractor/scrippsnetworks"
	_ "github.com/godl/godl/internal/extractor/scrolller"
	_ "github.com/godl/godl/internal/extractor/sejmpl"
	_ "github.com/godl/godl/internal/extractor/sen"
	_ "github.com/godl/godl/internal/extractor/senalcolombia"
	_ "github.com/godl/godl/internal/extractor/senategov"
	_ "github.com/godl/godl/internal/extractor/servus"
	_ "github.com/godl/godl/internal/extractor/sevenplus"
	_ "github.com/godl/godl/internal/extractor/sexu"
	_ "github.com/godl/godl/internal/extractor/seznamzpravy"
	_ "github.com/godl/godl/internal/extractor/shahid"
	_ "github.com/godl/godl/internal/extractor/sharepoint"
	_ "github.com/godl/godl/internal/extractor/shemaroome"
	_ "github.com/godl/godl/internal/extractor/shiey"
	_ "github.com/godl/godl/internal/extractor/showroomlive"
	_ "github.com/godl/godl/internal/extractor/sibnet"
	_ "github.com/godl/godl/internal/extractor/simplecast"
	_ "github.com/godl/godl/internal/extractor/sina"
	_ "github.com/godl/godl/internal/extractor/skeb"
	_ "github.com/godl/godl/internal/extractor/sky"
	_ "github.com/godl/godl/internal/extractor/skyit"
	_ "github.com/godl/godl/internal/extractor/skylinewebcams"
	_ "github.com/godl/godl/internal/extractor/skynewsarabia"
	_ "github.com/godl/godl/internal/extractor/skynewsau"
	_ "github.com/godl/godl/internal/extractor/slideshare"
	_ "github.com/godl/godl/internal/extractor/slideslive"
	_ "github.com/godl/godl/internal/extractor/slutload"
	_ "github.com/godl/godl/internal/extractor/smotrim"
	_ "github.com/godl/godl/internal/extractor/snapchat"
	_ "github.com/godl/godl/internal/extractor/softwhiteunderbelly"
	_ "github.com/godl/godl/internal/extractor/sohu"
	_ "github.com/godl/godl/internal/extractor/sonyliv"
	_ "github.com/godl/godl/internal/extractor/soundcloud"
	_ "github.com/godl/godl/internal/extractor/soundgasm"
	_ "github.com/godl/godl/internal/extractor/southpark"
	_ "github.com/godl/godl/internal/extractor/sovietscloset"
	_ "github.com/godl/godl/internal/extractor/spankbang"
	_ "github.com/godl/godl/internal/extractor/spiegel"
	_ "github.com/godl/godl/internal/extractor/sport5"
	_ "github.com/godl/godl/internal/extractor/sportbox"
	_ "github.com/godl/godl/internal/extractor/sportdeutschland"
	_ "github.com/godl/godl/internal/extractor/spreaker"
	_ "github.com/godl/godl/internal/extractor/sproutvideo"
	_ "github.com/godl/godl/internal/extractor/spwn"
	_ "github.com/godl/godl/internal/extractor/srgssr"
	_ "github.com/godl/godl/internal/extractor/srmediathek"
	_ "github.com/godl/godl/internal/extractor/stacommu"
	_ "github.com/godl/godl/internal/extractor/stageplus"
	_ "github.com/godl/godl/internal/extractor/startrek"
	_ "github.com/godl/godl/internal/extractor/startv"
	_ "github.com/godl/godl/internal/extractor/steam"
	_ "github.com/godl/godl/internal/extractor/storyfire"
	_ "github.com/godl/godl/internal/extractor/streaks"
	_ "github.com/godl/godl/internal/extractor/streamable"
	_ "github.com/godl/godl/internal/extractor/streamcz"
	_ "github.com/godl/godl/internal/extractor/streetvoice"
	_ "github.com/godl/godl/internal/extractor/stripchat"
	_ "github.com/godl/godl/internal/extractor/studyflix"
	_ "github.com/godl/godl/internal/extractor/stv"
	_ "github.com/godl/godl/internal/extractor/subsplash"
	_ "github.com/godl/godl/internal/extractor/substack"
	_ "github.com/godl/godl/internal/extractor/sunporno"
	_ "github.com/godl/godl/internal/extractor/sverigesradio"
	_ "github.com/godl/godl/internal/extractor/svt"
	_ "github.com/godl/godl/internal/extractor/sztvhu"
	_ "github.com/godl/godl/internal/extractor/tagesschau"
	_ "github.com/godl/godl/internal/extractor/taptap"
	_ "github.com/godl/godl/internal/extractor/tarangplus"
	_ "github.com/godl/godl/internal/extractor/tass"
	_ "github.com/godl/godl/internal/extractor/tbs"
	_ "github.com/godl/godl/internal/extractor/tbsjp"
	_ "github.com/godl/godl/internal/extractor/teachable"
	_ "github.com/godl/godl/internal/extractor/teachertube"
	_ "github.com/godl/godl/internal/extractor/teachingchannel"
	_ "github.com/godl/godl/internal/extractor/teamcoco"
	_ "github.com/godl/godl/internal/extractor/teamtreehouse"
	_ "github.com/godl/godl/internal/extractor/ted"
	_ "github.com/godl/godl/internal/extractor/tele13"
	_ "github.com/godl/godl/internal/extractor/tele5"
	_ "github.com/godl/godl/internal/extractor/telebruxelles"
	_ "github.com/godl/godl/internal/extractor/telecaribe"
	_ "github.com/godl/godl/internal/extractor/telecinco"
	_ "github.com/godl/godl/internal/extractor/telegraaf"
	_ "github.com/godl/godl/internal/extractor/telegram"
	_ "github.com/godl/godl/internal/extractor/telemb"
	_ "github.com/godl/godl/internal/extractor/telemundo"
	_ "github.com/godl/godl/internal/extractor/telequebec"
	_ "github.com/godl/godl/internal/extractor/teletask"
	_ "github.com/godl/godl/internal/extractor/telewebion"
	_ "github.com/godl/godl/internal/extractor/tencent"
	_ "github.com/godl/godl/internal/extractor/tennistv"
	_ "github.com/godl/godl/internal/extractor/tenplay"
	_ "github.com/godl/godl/internal/extractor/testurl"
	_ "github.com/godl/godl/internal/extractor/tf1"
	_ "github.com/godl/godl/internal/extractor/tfo"
	_ "github.com/godl/godl/internal/extractor/thechosen"
	_ "github.com/godl/godl/internal/extractor/theguardian"
	_ "github.com/godl/godl/internal/extractor/thehighwire"
	_ "github.com/godl/godl/internal/extractor/theintercept"
	_ "github.com/godl/godl/internal/extractor/theplatform"
	_ "github.com/godl/godl/internal/extractor/thestar"
	_ "github.com/godl/godl/internal/extractor/thesun"
	_ "github.com/godl/godl/internal/extractor/theweatherchannel"
	_ "github.com/godl/godl/internal/extractor/thisamericanlife"
	_ "github.com/godl/godl/internal/extractor/thisoldhouse"
	_ "github.com/godl/godl/internal/extractor/thisvid"
	_ "github.com/godl/godl/internal/extractor/threeqsdn"
	_ "github.com/godl/godl/internal/extractor/threespeak"
	_ "github.com/godl/godl/internal/extractor/tiktok"
	_ "github.com/godl/godl/internal/extractor/tmz"
	_ "github.com/godl/godl/internal/extractor/tnaflix"
	_ "github.com/godl/godl/internal/extractor/toggle"
	_ "github.com/godl/godl/internal/extractor/toggo"
	_ "github.com/godl/godl/internal/extractor/tonline"
	_ "github.com/godl/godl/internal/extractor/toongoggles"
	_ "github.com/godl/godl/internal/extractor/toutiao"
	_ "github.com/godl/godl/internal/extractor/toutv"
	_ "github.com/godl/godl/internal/extractor/toypics"
	_ "github.com/godl/godl/internal/extractor/trtcocuk"
	_ "github.com/godl/godl/internal/extractor/trtworld"
	_ "github.com/godl/godl/internal/extractor/trueid"
	_ "github.com/godl/godl/internal/extractor/trunews"
	_ "github.com/godl/godl/internal/extractor/truth"
	_ "github.com/godl/godl/internal/extractor/tube8"
	_ "github.com/godl/godl/internal/extractor/tubetugraz"
	_ "github.com/godl/godl/internal/extractor/tubitv"
	_ "github.com/godl/godl/internal/extractor/tumblr"
	_ "github.com/godl/godl/internal/extractor/tunein"
	_ "github.com/godl/godl/internal/extractor/turner"
	_ "github.com/godl/godl/internal/extractor/tv2"
	_ "github.com/godl/godl/internal/extractor/tv24ua"
	_ "github.com/godl/godl/internal/extractor/tv2dk"
	_ "github.com/godl/godl/internal/extractor/tv2hu"
	_ "github.com/godl/godl/internal/extractor/tv4"
	_ "github.com/godl/godl/internal/extractor/tv5mondeplus"
	_ "github.com/godl/godl/internal/extractor/tv5unis"
	_ "github.com/godl/godl/internal/extractor/tva"
	_ "github.com/godl/godl/internal/extractor/tvanouvelles"
	_ "github.com/godl/godl/internal/extractor/tvc"
	_ "github.com/godl/godl/internal/extractor/tver"
	_ "github.com/godl/godl/internal/extractor/tvigle"
	_ "github.com/godl/godl/internal/extractor/tviplayer"
	_ "github.com/godl/godl/internal/extractor/tvn24"
	_ "github.com/godl/godl/internal/extractor/tvnoe"
	_ "github.com/godl/godl/internal/extractor/tvo"
	_ "github.com/godl/godl/internal/extractor/tvopengr"
	_ "github.com/godl/godl/internal/extractor/tvp"
	_ "github.com/godl/godl/internal/extractor/tvplay"
	_ "github.com/godl/godl/internal/extractor/tvw"
	_ "github.com/godl/godl/internal/extractor/tweakers"
	_ "github.com/godl/godl/internal/extractor/twentymin"
	_ "github.com/godl/godl/internal/extractor/twentythreevideo"
	_ "github.com/godl/godl/internal/extractor/twitcasting"
	_ "github.com/godl/godl/internal/extractor/twitch"
	_ "github.com/godl/godl/internal/extractor/twitter"
	_ "github.com/godl/godl/internal/extractor/txxx"
	_ "github.com/godl/godl/internal/extractor/udemy"
	_ "github.com/godl/godl/internal/extractor/udn"
	_ "github.com/godl/godl/internal/extractor/ufctv"
	_ "github.com/godl/godl/internal/extractor/ukcolumn"
	_ "github.com/godl/godl/internal/extractor/uliza"
	_ "github.com/godl/godl/internal/extractor/umg"
	_ "github.com/godl/godl/internal/extractor/unistra"
	_ "github.com/godl/godl/internal/extractor/unitednations"
	_ "github.com/godl/godl/internal/extractor/unity"
	_ "github.com/godl/godl/internal/extractor/unsupported"
	_ "github.com/godl/godl/internal/extractor/uol"
	_ "github.com/godl/godl/internal/extractor/uplynk"
	_ "github.com/godl/godl/internal/extractor/urort"
	_ "github.com/godl/godl/internal/extractor/urplay"
	_ "github.com/godl/godl/internal/extractor/usanetwork"
	_ "github.com/godl/godl/internal/extractor/usatoday"
	_ "github.com/godl/godl/internal/extractor/ustream"
	_ "github.com/godl/godl/internal/extractor/ustudio"
	_ "github.com/godl/godl/internal/extractor/varzesh3"
	_ "github.com/godl/godl/internal/extractor/vbox7"
	_ "github.com/godl/godl/internal/extractor/veo"
	_ "github.com/godl/godl/internal/extractor/vevo"
	_ "github.com/godl/godl/internal/extractor/vgtv"
	_ "github.com/godl/godl/internal/extractor/vh1"
	_ "github.com/godl/godl/internal/extractor/vice"
	_ "github.com/godl/godl/internal/extractor/viddler"
	_ "github.com/godl/godl/internal/extractor/videa"
	_ "github.com/godl/godl/internal/extractor/videocampus_sachsen"
	_ "github.com/godl/godl/internal/extractor/videoken"
	_ "github.com/godl/godl/internal/extractor/videopress"
	_ "github.com/godl/godl/internal/extractor/vidflex"
	_ "github.com/godl/godl/internal/extractor/vidio"
	_ "github.com/godl/godl/internal/extractor/vidlii"
	_ "github.com/godl/godl/internal/extractor/vidly"
	_ "github.com/godl/godl/internal/extractor/vidyard"
	_ "github.com/godl/godl/internal/extractor/viewlift"
	_ "github.com/godl/godl/internal/extractor/viidea"
	_ "github.com/godl/godl/internal/extractor/vimeo"
	_ "github.com/godl/godl/internal/extractor/viously"
	_ "github.com/godl/godl/internal/extractor/viqeo"
	_ "github.com/godl/godl/internal/extractor/visir"
	_ "github.com/godl/godl/internal/extractor/viu"
	_ "github.com/godl/godl/internal/extractor/vk"
	_ "github.com/godl/godl/internal/extractor/vocaroo"
	_ "github.com/godl/godl/internal/extractor/vodplatform"
	_ "github.com/godl/godl/internal/extractor/voicy"
	_ "github.com/godl/godl/internal/extractor/volejtv"
	_ "github.com/godl/godl/internal/extractor/voxmedia"
	_ "github.com/godl/godl/internal/extractor/vrsquare"
	_ "github.com/godl/godl/internal/extractor/vrt"
	_ "github.com/godl/godl/internal/extractor/vtm"
	_ "github.com/godl/godl/internal/extractor/vtv"
	_ "github.com/godl/godl/internal/extractor/walla"
	_ "github.com/godl/godl/internal/extractor/washingtonpost"
	_ "github.com/godl/godl/internal/extractor/wat"
	_ "github.com/godl/godl/internal/extractor/wdr"
	_ "github.com/godl/godl/internal/extractor/webcamerapl"
	_ "github.com/godl/godl/internal/extractor/webcaster"
	_ "github.com/godl/godl/internal/extractor/webofstories"
	_ "github.com/godl/godl/internal/extractor/weibo"
	_ "github.com/godl/godl/internal/extractor/weiqitv"
	_ "github.com/godl/godl/internal/extractor/weverse"
	_ "github.com/godl/godl/internal/extractor/wevidi"
	_ "github.com/godl/godl/internal/extractor/whowatch"
	_ "github.com/godl/godl/internal/extractor/whyp"
	_ "github.com/godl/godl/internal/extractor/wikimedia"
	_ "github.com/godl/godl/internal/extractor/wimbledon"
	_ "github.com/godl/godl/internal/extractor/wimtv"
	_ "github.com/godl/godl/internal/extractor/wistia"
	_ "github.com/godl/godl/internal/extractor/wordpress"
	_ "github.com/godl/godl/internal/extractor/worldstarhiphop"
	_ "github.com/godl/godl/internal/extractor/wppilot"
	_ "github.com/godl/godl/internal/extractor/wrestleuniverse"
	_ "github.com/godl/godl/internal/extractor/wsj"
	_ "github.com/godl/godl/internal/extractor/wwe"
	_ "github.com/godl/godl/internal/extractor/wykop"
	_ "github.com/godl/godl/internal/extractor/xboxclips"
	_ "github.com/godl/godl/internal/extractor/xhamster"
	_ "github.com/godl/godl/internal/extractor/xiaohongshu"
	_ "github.com/godl/godl/internal/extractor/ximalaya"
	_ "github.com/godl/godl/internal/extractor/xinpianchang"
	_ "github.com/godl/godl/internal/extractor/xminus"
	_ "github.com/godl/godl/internal/extractor/xnxx"
	_ "github.com/godl/godl/internal/extractor/xvideos"
	_ "github.com/godl/godl/internal/extractor/xxxymovies"
	_ "github.com/godl/godl/internal/extractor/yahoo"
	_ "github.com/godl/godl/internal/extractor/yandexdisk"
	_ "github.com/godl/godl/internal/extractor/yandexmusic"
	_ "github.com/godl/godl/internal/extractor/yandexvideo"
	_ "github.com/godl/godl/internal/extractor/yapfiles"
	_ "github.com/godl/godl/internal/extractor/yappy"
	_ "github.com/godl/godl/internal/extractor/yfanefa"
	_ "github.com/godl/godl/internal/extractor/yle_areena"
	_ "github.com/godl/godl/internal/extractor/youjizz"
	_ "github.com/godl/godl/internal/extractor/youku"
	_ "github.com/godl/godl/internal/extractor/younow"
	_ "github.com/godl/godl/internal/extractor/youporn"
	"github.com/godl/godl/internal/extractor/youtube"
	_ "github.com/godl/godl/internal/extractor/zaiko"
	_ "github.com/godl/godl/internal/extractor/zan"
	_ "github.com/godl/godl/internal/extractor/zapiks"
	_ "github.com/godl/godl/internal/extractor/zattoo"
	_ "github.com/godl/godl/internal/extractor/zdf"
	_ "github.com/godl/godl/internal/extractor/zeenews"
	_ "github.com/godl/godl/internal/extractor/zenporn"
	_ "github.com/godl/godl/internal/extractor/zetland"
	_ "github.com/godl/godl/internal/extractor/zhihu"
	_ "github.com/godl/godl/internal/extractor/zingmp3"
	_ "github.com/godl/godl/internal/extractor/zoom"
	_ "github.com/godl/godl/internal/extractor/zype"
)

// Version — текущая версия godl (синхронизирована с internal/version).
const Version = version.Version

type options struct {
	Output              string
	Paths               string
	ConfigLocations     string
	IgnoreConfig        bool
	Silent              bool
	IgnoreErrors        bool
	Simulate            bool
	SkipDownload        bool
	NoOverwrites        bool
	Info                bool
	ListFormats         bool
	ListExtractors      bool
	DumpJSON            bool
	PrintTemplate       string
	WriteInfoJSON       bool
	WriteDescription    bool
	Version             bool
	Update              bool
	RmCacheDir          bool
	Format              string
	FormatSort          string
	MatchFilter         string
	CompatOptions       string
	UsePostprocessor    string
	Completion          string
	MergeFormat         string
	ExtractAudio        bool
	AudioFormat         string
	AudioQuality        string
	RemuxVideo          string
	AddMetadata         bool
	EmbedThumbnail      bool
	XAttrs              bool
	SponsorBlockMark    string
	RemoveChapters      string
	ParseMetadata       string
	ExecAfter           string
	KeepVideo           bool
	Cookies             string
	CookiesFromBrowser  string
	BatchFile           string
	DownloadArchive     string
	PlaylistItems       string
	NoPlaylist          bool
	WriteSubs           bool
	SubLangs            string
	ConvertSubs         string
	WriteThumbnail      bool
	Proxy               string
	Impersonate         string
	ExternalDownloader  string
	LimitRate           string
	ConcurrentFragments int
	Retries             int
	PlayerClients       string

	compiledFilter *utils.MatchFilter
	compat         *cfgopts.CompatOptions
	extraPPs       []cfgopts.PostprocessorSpec
	Extra          *ExtendedFlags
}

// Run — точка входа CLI. Возвращает код выхода.
func Run(args []string) int {
	globals.InCLI.Set(true)
	globals.AllExtractorsLoaded.Set(true)

	// Подгружаем пользовательский конфиг (~/.config/godl/config), если не передан --ignore-config.
	args = prependConfigArgs(args)

	fs := flag.NewFlagSet("godl", flag.ContinueOnError)
	var o options

	fs.StringVar(&o.Output, "o", "", "шаблон выходного файла (например '%(title)s [%(id)s].%(ext)s')")
	fs.StringVar(&o.Paths, "P", "", "целевая директория для сохранения скачанных файлов (--paths)")
	fs.StringVar(&o.ConfigLocations, "config-locations", "", "путь к файлу конфигурации (аналог yt-dlp)")
	fs.BoolVar(&o.IgnoreConfig, "ignore-config", false, "не читать стандартные файлы конфигурации")
	fs.BoolVar(&o.Silent, "q", false, "тихий режим")
	fs.BoolVar(&o.IgnoreErrors, "i", false, "продолжать при ошибках в плейлистах и пакетных списках")
	fs.BoolVar(&o.Simulate, "s", false, "симуляция: не скачивать видео и не записывать на диск")
	fs.BoolVar(&o.SkipDownload, "skip-download", false, "не скачивать само видео (но можно сохранять субтитры/JSON/превью)")
	fs.BoolVar(&o.NoOverwrites, "w", false, "не перезаписывать существующие файлы (--no-overwrites)")
	fs.BoolVar(&o.Info, "I", false, "только информация (без скачивания)")
	fs.BoolVar(&o.ListFormats, "F", false, "список доступных форматов")
	fs.BoolVar(&o.ListExtractors, "list-extractors", false, "вывести список всех поддерживаемых экстракторов и выйти")
	fs.BoolVar(&o.DumpJSON, "j", false, "дамп info_dict в JSON")
	fs.StringVar(&o.PrintTemplate, "print", "", "вывести шаблон метаданных и не скачивать (напр. '%(title)s')")
	fs.BoolVar(&o.WriteInfoJSON, "write-info-json", false, "записать метаданные видео в .info.json")
	fs.BoolVar(&o.WriteDescription, "write-description", false, "записать описание видео в .description")
	fs.BoolVar(&o.Version, "version", false, "вывести версию godl")
	fs.BoolVar(&o.Update, "U", false, "проверить обновления godl на GitHub Releases")
	fs.BoolVar(&o.RmCacheDir, "rm-cache-dir", false, "удалить файловый кэш godl и выйти")

	fs.StringVar(&o.Format, "f", "bv*+ba/b", "селектор формата: best, worst, bv+ba, [height<=720], <id>")
	fs.StringVar(&o.FormatSort, "S", "", "матрица сортировки форматов (например 'res:1080,codec:h264,+size')")
	fs.StringVar(&o.FormatSort, "format-sort", "", "матрица сортировки форматов (-S)")
	fs.StringVar(&o.MatchFilter, "match-filter", "", "фильтр видео по метаданным (например 'duration < 600 & !is_live')")
	fs.StringVar(&o.CompatOptions, "compat-options", "", "опции совместимости yt-dlp (youtube-dl, filename, format-sort и т.д.)")
	fs.StringVar(&o.UsePostprocessor, "use-postprocessor", "", "включить постпроцессоры NAME[:K=V;...] через запятую")
	fs.StringVar(&o.Completion, "completion", "", "сгенерировать скрипт автодополнения оболочки: bash, zsh, fish")
	fs.StringVar(&o.MergeFormat, "merge-output-format", "", "контейнер склейки bv+ba: mp4, mkv, webm")
	fs.BoolVar(&o.ExtractAudio, "x", false, "извлечь только аудио (требуется ffmpeg)")
	fs.StringVar(&o.AudioFormat, "audio-format", "mp3", "формат аудио при -x: mp3, m4a, opus, flac, wav")
	fs.StringVar(&o.AudioQuality, "audio-quality", "5", "качество аудио ffmpeg (0=лучшее .. 10=худшее)")
	fs.StringVar(&o.RemuxVideo, "remux-video", "", "переупаковать видео в контейнер (mp4/mkv/webm)")
	fs.BoolVar(&o.AddMetadata, "add-metadata", false, "записать метаданные (title, artist, date) через ffmpeg")
	fs.BoolVar(&o.EmbedThumbnail, "embed-thumbnail", false, "встроить обложку в медиафайл через ffmpeg")
	fs.BoolVar(&o.XAttrs, "xattrs", false, "записать метаданные в расширенные атрибуты файла (xattr)")
	fs.StringVar(&o.SponsorBlockMark, "sponsorblock-mark", "", "отметить главы SponsorBlock (например 'all' или 'sponsor,intro')")
	fs.StringVar(&o.RemoveChapters, "remove-chapters", "", "вырезать главы по регулярному выражению через ffmpeg")
	fs.StringVar(&o.ParseMetadata, "parse-metadata", "", "правило разбора метаданных FIELD:REGEX (например 'title:%(artist)s - %(title)s')")
	fs.StringVar(&o.ExecAfter, "exec", "", "команда после скачивания каждого файла (подстановка {})")
	fs.BoolVar(&o.KeepVideo, "k", false, "не удалять исходные дорожки после склейки/-x")

	fs.StringVar(&o.Cookies, "cookies", "", "файл куки (Netscape cookies.txt или JSON)")
	fs.StringVar(&o.CookiesFromBrowser, "cookies-from-browser", "", "извлечь куки из профиля браузера BROWSER[+KEYRING][:PROFILE][::CONTAINER]")
	fs.StringVar(&o.BatchFile, "a", "", "файл со списком URL для пакетной загрузки (по одному в строке)")
	fs.StringVar(&o.DownloadArchive, "download-archive", "", "файл архива скачанных видео (<extractor> <id>)")
	fs.StringVar(&o.PlaylistItems, "playlist-items", "", "выбор элементов плейлиста (например '1:5,8,-1')")
	fs.BoolVar(&o.NoPlaylist, "no-playlist", false, "скачивать только видео, игнорируя &list=")

	fs.BoolVar(&o.WriteSubs, "write-subs", false, "скачивать субтитры")
	fs.StringVar(&o.SubLangs, "sub-langs", "ru,en", "языки субтитров через запятую (или 'all')")
	fs.StringVar(&o.ConvertSubs, "convert-subs", "", "конвертировать субтитры (например 'srt')")
	fs.BoolVar(&o.WriteThumbnail, "write-thumbnail", false, "скачивать превью (обложку)")

	fs.StringVar(&o.Proxy, "proxy", "", "HTTP/HTTPS/SOCKS4/SOCKS5 прокси URL (напр. socks5://127.0.0.1:1080)")
	fs.StringVar(&o.Impersonate, "impersonate", "", "профиль заголовков браузера: chrome, firefox, safari")
	fs.StringVar(&o.ExternalDownloader, "downloader", "", "внешний загрузчик: aria2c, curl, wget, ffmpeg")
	fs.StringVar(&o.LimitRate, "r", "", "лимит скорости скачивания (например 2M, 500K)")
	fs.IntVar(&o.ConcurrentFragments, "N", 4, "число параллельных потоков для HLS/DASH-сегментов")
	fs.IntVar(&o.Retries, "retries", 3, "число повторов HTTP-запросов")
	fs.StringVar(&o.PlayerClients, "extractor-clients", "", "клиенты YouTube InnerTube через запятую (ios,android,tv,web)")

	RegisterAllREADMEFlags(fs, &o)

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `%s — загрузчик видео и аудио (переписывание yt-dlp на Go)

Использование: godl [опции] URL [URL...]
Поддерживаются префиксы поиска: ytsearch:запрос, ytsearch5:запрос

Опции:
`, version.FullString())
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nЗарегистрированные экстракторы (%d): %s\n", len(extractor.Names()), strings.Join(extractor.Names(), ", "))
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if o.Version {
		fmt.Println(version.FullString())
		return 0
	}
	if o.ListExtractors {
		for _, n := range extractor.Names() {
			fmt.Println(n)
		}
		fmt.Println("generic")
		return 0
	}
	if o.Completion != "" {
		script, err := GenerateCompletion(o.Completion)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] --completion: %v\n", err)
			return 1
		}
		fmt.Print(script)
		return 0
	}
	if o.RmCacheDir {
		c := cache.New(o.Extra.Get("cache-dir"))
		if err := c.Remove(); err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] очистка кэша: %v\n", err)
			return 1
		}
		if !o.Silent {
			fmt.Printf("Кэш удалён: %s\n", c.RootDir)
		}
		if len(fs.Args()) == 0 && o.BatchFile == "" {
			return 0
		}
	}

	client := utils.NewClient()
	client.Retries = o.Retries
	if o.Update {
		rel, hasNew, err := update.New(client).CheckLatest(context.Background())
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] %v\n", err)
			return 1
		}
		if hasNew {
			fmt.Printf("Доступна новая версия %s: %s\n", rel.TagName, rel.HTMLURL)
		} else {
			fmt.Printf("Установлена актуальная версия %s\n", version.FullString())
		}
		return 0
	}

	urls := append([]string(nil), fs.Args()...)
	if o.BatchFile != "" {
		batchURLs, err := readBatchFile(o.BatchFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] batch-file %s: %v\n", o.BatchFile, err)
			return 1
		}
		urls = append(urls, batchURLs...)
	}
	if len(urls) == 0 {
		fs.Usage()
		return 2
	}

	if o.Impersonate != "" {
		if prof, ok := networking.GetProfile(o.Impersonate); ok {
			client.UA = prof.UserAgent
			for k, v := range prof.Headers {
				client.Headers[k] = v
			}
		} else {
			fmt.Fprintf(os.Stderr, "[ошибка] неизвестный профиль --impersonate %q (доступны: chrome, firefox, safari)\n", o.Impersonate)
			return 1
		}
	}
	if o.Proxy != "" {
		if err := configureClientProxy(client, o.Proxy); err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] %v\n", err)
			return 1
		}
	}
	if err := configureClientTLSAndHeaders(client, o.Extra); err != nil {
		fmt.Fprintf(os.Stderr, "[ошибка] %v\n", err)
		return 1
	}
	if o.Cookies != "" {
		cks, err := utils.LoadCookies(o.Cookies)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] cookies %s: %v\n", o.Cookies, err)
			return 1
		}
		client.Cookies = cks
	}
	if o.CookiesFromBrowser != "" {
		jar, err := cookies.LoadFromBrowser(o.CookiesFromBrowser)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] --cookies-from-browser %s: %v\n", o.CookiesFromBrowser, err)
			return 1
		}
		client.Cookies = append(client.Cookies, jar.Items...)
	}
	if o.MatchFilter != "" {
		mf, err := utils.CompileMatchFilter(o.MatchFilter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] --match-filter: %v\n", err)
			return 1
		}
		o.compiledFilter = mf
	}
	if o.CompatOptions != "" {
		o.compat = cfgopts.ParseCompatOptions(o.CompatOptions)
	}
	if o.UsePostprocessor != "" {
		pps, err := cfgopts.ParseUsePostprocessor(o.UsePostprocessor)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] --use-postprocessor: %v\n", err)
			return 1
		}
		o.extraPPs = pps
	}

	var archive *utils.Archive
	if o.DownloadArchive != "" {
		var err error
		archive, err = utils.OpenArchive(o.DownloadArchive)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] download-archive: %v\n", err)
			return 1
		}
	}

	dl := downloader.New(client)
	dl.Quiet = o.Silent
	dl.ConcurrentFragments = o.ConcurrentFragments
	if o.LimitRate != "" {
		limit, err := utils.ParseByteSize(o.LimitRate)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] --limit-rate %s: %v\n", o.LimitRate, err)
			return 1
		}
		dl.RateLimit = limit
	}

	var clients []string
	if strings.TrimSpace(o.PlayerClients) != "" {
		for _, c := range strings.Split(o.PlayerClients, ",") {
			if c = strings.TrimSpace(c); c != "" {
				clients = append(clients, c)
			}
		}
	}

	opts := &extractor.Options{
		Client:        client,
		PlaylistItems: o.PlaylistItems,
		NoPlaylist:    o.NoPlaylist,
		PlayerClients: clients,
	}
	ff := postprocess.NewFFmpeg()
	if ffLoc := o.Extra.Get("ffmpeg-location"); ffLoc != "" {
		ff.BinPath = ffLoc
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	exitCode := 0
	for _, raw := range urls {
		if ctx.Err() != nil {
			break
		}
		if err := processURL(ctx, raw, opts, dl, ff, archive, &o); err != nil {
			fmt.Fprintf(os.Stderr, "[ошибка] %s: %v\n", raw, err)
			if !o.IgnoreErrors {
				exitCode = 1
			}
		}
	}
	return exitCode
}

func configureClientProxy(client *utils.Client, proxyURL string) error {
	var tr *http.Transport
	if existing, ok := client.C.Transport.(*http.Transport); ok && existing != nil {
		tr = existing.Clone()
	} else {
		tr = http.DefaultTransport.(*http.Transport).Clone()
	}
	if err := networking.ConfigureTransportProxy(tr, proxyURL); err != nil {
		return err
	}
	client.C.Transport = tr
	return nil
}

func configureClientTLSAndHeaders(client *utils.Client, extra *ExtendedFlags) error {
	if extra == nil {
		return nil
	}
	if ua := extra.Get("user-agent"); ua != "" {
		client.UA = ua
	}
	if ref := extra.Get("referer"); ref != "" {
		client.Headers["Referer"] = ref
	}
	for _, h := range extra.GetAll("add-headers") {
		if k, v, ok := strings.Cut(h, ":"); ok {
			client.Headers[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	skipTLS := extra.Bool("no-check-certificates")
	certPath := extra.Get("client-certificate")
	keyPath := extra.Get("client-certificate-key")
	if !skipTLS && certPath == "" {
		return nil
	}
	var tr *http.Transport
	if existing, ok := client.C.Transport.(*http.Transport); ok && existing != nil {
		tr = existing.Clone()
	} else {
		tr = http.DefaultTransport.(*http.Transport).Clone()
	}
	tlsCfg := tr.TLSClientConfig
	if tlsCfg == nil {
		tlsCfg = &tls.Config{}
	} else {
		tlsCfg = tlsCfg.Clone()
	}
	if skipTLS {
		tlsCfg.InsecureSkipVerify = true
	}
	if certPath != "" {
		if keyPath == "" {
			keyPath = certPath
		}
		cert, err := tls.LoadX509KeyPair(certPath, keyPath)
		if err != nil {
			return fmt.Errorf("client-certificate: %w", err)
		}
		tlsCfg.Certificates = append(tlsCfg.Certificates, cert)
	}
	tr.TLSClientConfig = tlsCfg
	client.C.Transport = tr
	return nil
}

func prependConfigArgs(args []string) []string {
	var customPath string
	for i := 0; i < len(args); i++ {
		if args[i] == "--ignore-config" || args[i] == "-ignore-config" {
			return args
		}
		if (args[i] == "--config-locations" || args[i] == "-config-locations") && i+1 < len(args) {
			customPath = args[i+1]
		}
	}
	var paths []string
	if customPath != "" {
		paths = []string{customPath}
	} else {
		paths = cfgopts.DefaultConfigPaths()
	}
	var extra []string
	for _, p := range paths {
		if cfgArgs, err := cfgopts.ParseConfigFile(p); err == nil && len(cfgArgs) > 0 {
			extra = append(extra, cfgArgs...)
			break
		}
	}
	if len(extra) == 0 {
		return args
	}
	return append(extra, args...)
}

func readBatchFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var urls []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		urls = append(urls, line)
	}
	return urls, sc.Err()
}

func processURL(ctx context.Context, raw string, opts *extractor.Options, dl *downloader.Downloader, ff *postprocess.FFmpeg, archive *utils.Archive, o *options) error {
	info, err := resolve(ctx, raw, opts)
	if err != nil {
		return err
	}
	if o.DumpJSON || o.Extra.Bool("J", "dump-single-json") {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(info)
	}
	if o.Extra.Bool("e", "get-title") {
		fmt.Println(info.Title)
		return nil
	}
	if o.Extra.Bool("g", "get-url") {
		if sel, serr := selector.PickSorted(info, o.Format, o.FormatSort); serr == nil {
			for _, f := range sel.Formats() {
				fmt.Println(f.URL)
			}
		} else if info.URL != "" {
			fmt.Println(info.URL)
		}
		return nil
	}
	if da := o.Extra.Get("dateafter"); da != "" && info.UploadDate != "" && info.UploadDate < da {
		return nil
	}
	if db := o.Extra.Get("datebefore"); db != "" && info.UploadDate != "" && info.UploadDate > db {
		return nil
	}
	if o.PrintTemplate != "" {
		tmpl := o.PrintTemplate
		if !strings.Contains(tmpl, "%(") {
			tmpl = "%(" + tmpl + ")s"
		}
		fmt.Println(utils.RenderTemplate(tmpl, info, nil, ""))
		return nil
	}
	if !o.Silent {
		printInfo(info)
	}
	if len(info.Entries) > 0 {
		for _, entry := range info.Entries {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if archive != nil && archive.Has(entry.Extractor, entry.ID) {
				if !o.Silent {
					fmt.Printf("[архив] пропуск %s (%s уже скачано)\n", entry.Title, entry.ID)
				}
				continue
			}
			if o.Info || o.Simulate {
				if !o.Silent {
					fmt.Printf("  [%d/%d] %s (%s)\n", entry.PlaylistIndex, entry.PlaylistCount, entry.Title, entry.ID)
				}
				continue
			}
			full := entry
			if len(full.Formats) == 0 {
				resolved, err := resolve(ctx, entry.URL, &extractor.Options{
					Client:        opts.Client,
					NoPlaylist:    true,
					PlayerClients: opts.PlayerClients,
				})
				if err != nil {
					fmt.Fprintf(os.Stderr, "[ошибка] элемент %s: %v\n", entry.ID, err)
					continue
				}
				full = resolved
				full.Playlist = entry.Playlist
				full.PlaylistID = entry.PlaylistID
				full.PlaylistIndex = entry.PlaylistIndex
				full.PlaylistCount = entry.PlaylistCount
			}
			if o.compiledFilter != nil {
				if ok, reason := o.compiledFilter.Match(full); !ok {
					if !o.Silent {
						fmt.Printf("[фильтр] пропуск %s (%s)\n", full.Title, reason)
					}
					continue
				}
			}
			if o.ListFormats {
				fsList := full.Formats
				if o.FormatSort != "" {
					fsList = selector.SortFormats(fsList, o.FormatSort)
				}
				printFormats(fsList)
				continue
			}
			if err := downloadAndPostprocess(ctx, full, dl, ff, archive, o); err != nil {
				fmt.Fprintf(os.Stderr, "[ошибка] элемент %s: %v\n", entry.ID, err)
			}
		}
		return nil
	}

	if o.compiledFilter != nil {
		if ok, reason := o.compiledFilter.Match(info); !ok {
			if !o.Silent {
				fmt.Printf("[фильтр] пропуск %s (%s)\n", info.Title, reason)
			}
			return nil
		}
	}
	if o.ListFormats {
		fsList := info.Formats
		if o.FormatSort != "" {
			fsList = selector.SortFormats(fsList, o.FormatSort)
		}
		printFormats(fsList)
		return nil
	}
	if o.Info || o.Simulate {
		return nil
	}
	if archive != nil && archive.Has(info.Extractor, info.ID) {
		if !o.Silent {
			fmt.Printf("[архив] пропуск %s (%s уже скачано)\n", info.Title, info.ID)
		}
		return nil
	}
	return downloadAndPostprocess(ctx, info, dl, ff, archive, o)
}

func resolve(ctx context.Context, raw string, opts *extractor.Options) (*model.VideoInfo, error) {
	if err := extractor.CheckCommonMistake(raw); err != nil {
		return nil, err
	}
	if _, _, ok := youtube.ParseSearchSpec(raw); ok {
		yt := &youtube.Extractor{}
		return yt.ExtractSearch(ctx, raw, opts)
	}
	if info, matched, err := extractor.MatchCommonProtocol(raw); matched {
		return info, err
	}
	if extractor.IsDirectURL(raw) {
		u, _ := url.Parse(raw)
		ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(u.Path)), ".")
		proto := downloader.DetectProtocol(raw, "")
		if proto == "m3u8" || proto == "dash" {
			ext = "mp4"
		}
		return &model.VideoInfo{
			ID:        filepath.Base(u.Path),
			Title:     strings.TrimSuffix(filepath.Base(u.Path), filepath.Ext(u.Path)),
			Extractor: "generic-direct",
			URL:       raw,
			Formats: []model.Format{{
				ID:       "direct",
				URL:      raw,
				Ext:      ext,
				HasVideo: true,
				HasAudio: true,
				Protocol: proto,
				Quality:  10000,
				Label:    "прямая ссылка",
			}},
		}, nil
	}
	e, u, err := extractor.Lookup(raw)
	if err != nil {
		g := &generic.Extractor{}
		return g.ExtractAny(ctx, raw, opts)
	}
	info, err := e.Extract(ctx, u, opts)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", e.Name(), err)
	}
	return info, nil
}

func printInfo(info *model.VideoInfo) {
	fmt.Printf("[%s] ID: %s\n", info.Extractor, info.ID)
	if info.Title != "" {
		fmt.Printf("Название:     %s\n", info.Title)
	}
	if info.Uploader != "" {
		fmt.Printf("Канал:        %s\n", info.Uploader)
	}
	if info.Duration > 0 {
		m := int(info.Duration) / 60
		s := int(info.Duration) % 60
		fmt.Printf("Длительность: %d:%02d\n", m, s)
	}
	if len(info.Subtitles) > 0 {
		fmt.Printf("Субтитры:     %d дорожек\n", len(info.Subtitles))
	}
	if len(info.Entries) > 0 {
		fmt.Printf("Плейлист:     %d элементов\n", len(info.Entries))
	}
}

func printFormats(formats []model.Format) {
	fs := make([]model.Format, len(formats))
	copy(fs, formats)
	sort.Slice(fs, func(i, j int) bool { return fs[i].Quality > fs[j].Quality })

	fmt.Printf("\n%-12s %-6s %-12s %-6s %-10s %-8s %-18s %s\n",
		"ID", "EXT", "RESOLUTION", "FPS", "FILESIZE", "PROTO", "CODECS", "MORE INFO")
	fmt.Println(strings.Repeat("-", 92))
	for _, f := range fs {
		fps := "-"
		if f.FPS > 0 {
			fps = fmt.Sprintf("%.0f", f.FPS)
		}
		size := "-"
		if f.Filesize > 0 {
			size = downloader.HumanSize(f.Filesize)
		} else if f.TBR > 0 {
			size = fmt.Sprintf("~%.0fk", f.TBR)
		}
		codecs := f.VCodec + "+" + f.ACodec
		if f.VCodec == "" && f.ACodec == "" {
			codecs = "-"
		}
		note := f.Label
		if f.IsAdaptive && !strings.Contains(note, "adaptive") {
			note = strings.TrimSpace(note + " [adaptive]")
		}
		fmt.Printf("%-12s %-6s %-12s %-6s %-10s %-8s %-18s %s\n",
			f.ID, f.Ext, f.Resolution(), fps, size, f.Protocol, codecs, note)
	}
}

func pickFormat(info *model.VideoInfo, expr string) (*selector.Selection, error) {
	return selector.Pick(info, expr)
}

func renderOutput(o *options, info *model.VideoInfo, f *model.Format, overrideExt string) string {
	return utils.RenderTemplate(o.Output, info, f, overrideExt)
}

func downloadAndPostprocess(ctx context.Context, info *model.VideoInfo, dl *downloader.Downloader, ff *postprocess.FFmpeg, archive *utils.Archive, o *options) error {
	if o.ParseMetadata != "" {
		mp, err := postprocess.NewMetadataParserPP([]string{o.ParseMetadata})
		if err != nil {
			return err
		}
		mp.Apply(info)
	}

	formatExpr := o.Format
	if o.ExtractAudio && formatExpr == "bv*+ba/b" {
		formatExpr = "ba/b"
	}
	sel, err := selector.PickSorted(info, formatExpr, o.FormatSort)
	if err != nil {
		return err
	}

	var progress downloader.ProgressFn
	if !o.Silent {
		progress = downloader.PrintProgress
	}

	var finalPath string
	if sel.NeedsMerge() {
		ext := o.MergeFormat
		if ext == "" {
			ext = sel.PrimaryExt()
		}
		finalPath = renderOutput(o, info, sel.Video, ext)
	} else {
		f := sel.Video
		if f == nil {
			f = sel.Audio
		}
		finalPath = renderOutput(o, info, f, "")
	}

	if o.WriteInfoJSON {
		if raw, err := json.MarshalIndent(info, "", "  "); err == nil {
			p := strings.TrimSuffix(finalPath, filepath.Ext(finalPath)) + ".info.json"
			_ = os.WriteFile(p, raw, 0o644)
		}
	}
	if o.WriteDescription && info.Description != "" {
		p := strings.TrimSuffix(finalPath, filepath.Ext(finalPath)) + ".description"
		_ = os.WriteFile(p, []byte(info.Description), 0o644)
	}

	if !o.SkipDownload {
		if o.NoOverwrites {
			if _, err := os.Stat(finalPath); err == nil {
				if !o.Silent {
					fmt.Printf("[пропуск] файл уже существует: %s\n", finalPath)
				}
				return nil
			}
		}

		if sel.NeedsMerge() {
			base := strings.TrimSuffix(finalPath, filepath.Ext(finalPath))
			videoTmp := base + ".f" + sel.Video.ID + "." + sel.Video.Ext
			audioTmp := base + ".f" + sel.Audio.ID + "." + sel.Audio.Ext

			if !o.Silent {
				fmt.Printf("[скачивание] видео %s (%s) + аудио %s (%s) → %s\n",
					sel.Video.ID, sel.Video.Label, sel.Audio.ID, sel.Audio.Label, finalPath)
			}
			if _, err := downloadStream(ctx, dl, sel.Video, videoTmp, o.ExternalDownloader, progress); err != nil {
				return err
			}
			if !o.Silent {
				fmt.Println()
			}
			if _, err := downloadStream(ctx, dl, sel.Audio, audioTmp, o.ExternalDownloader, progress); err != nil {
				return err
			}
			if !o.Silent {
				fmt.Println()
				fmt.Printf("[ffmpeg] склейка дорожек → %s\n", finalPath)
			}
			if err := ff.Merge(ctx, videoTmp, audioTmp, finalPath); err != nil {
				return err
			}
			if !o.KeepVideo {
				_ = os.Remove(videoTmp)
				_ = os.Remove(audioTmp)
			}
		} else {
			f := sel.Video
			if f == nil {
				f = sel.Audio
			}
			if !o.Silent {
				fmt.Printf("[скачивание] формат %s (%s) → %s\n", f.ID, f.Label, finalPath)
			}
			size, err := downloadStream(ctx, dl, f, finalPath, o.ExternalDownloader, progress)
			if err != nil {
				return err
			}
			if !o.Silent {
				fmt.Println()
				downloader.FinishProgress(finalPath, size)
			}
		}

		if o.ExtractAudio {
			if !o.Silent {
				fmt.Printf("[ffmpeg] извлечение аудио (%s)...\n", o.AudioFormat)
			}
			audioPath, err := ff.ExtractAudio(ctx, finalPath, o.AudioFormat, o.AudioQuality, o.KeepVideo)
			if err != nil {
				return err
			}
			finalPath = audioPath
		} else if o.RemuxVideo != "" {
			remuxed, err := ff.Remux(ctx, finalPath, o.RemuxVideo)
			if err != nil {
				return err
			}
			finalPath = remuxed
		}

		pipe := postprocess.NewPipeline()
		if o.SponsorBlockMark != "" && strings.HasPrefix(info.Extractor, "youtube") {
			pipe.Add(postprocess.NewSponsorBlockPP(dl.Client, strings.Split(o.SponsorBlockMark, ",")))
		}
		if o.RemoveChapters != "" {
			mc, err := postprocess.NewModifyChaptersPP(ff, []string{o.RemoveChapters})
			if err != nil {
				return err
			}
			pipe.Add(mc)
		}
		if o.EmbedThumbnail && info.Thumbnail != "" {
			pipe.Add(postprocess.NewEmbedThumbnailPP(ff, dl.Client))
		}
		if o.XAttrs {
			pipe.Add(postprocess.NewXAttrMetadataPP())
		}
		if o.Paths != "" {
			pipe.Add(postprocess.NewMoveFilesAfterDownloadPP(o.Paths))
		}
		if o.ExecAfter != "" {
			pipe.Add(postprocess.NewExecPP(o.ExecAfter))
		}
		for _, spec := range o.extraPPs {
			switch strings.ToLower(spec.Name) {
			case "xattrmetadata", "xattrs":
				pipe.Add(postprocess.NewXAttrMetadataPP())
			case "embedthumbnail":
				if info.Thumbnail != "" {
					pipe.Add(postprocess.NewEmbedThumbnailPP(ff, dl.Client))
				}
			case "sponsorblock":
				cats := []string{"all"}
				if c, ok := spec.Args["categories"]; ok && c != "" {
					cats = strings.Split(c, ",")
				}
				pipe.Add(postprocess.NewSponsorBlockPP(dl.Client, cats))
			case "exec":
				if cmd, ok := spec.Args["cmd"]; ok && cmd != "" {
					pipe.Add(postprocess.NewExecPP(cmd))
				}
			}
		}

		if o.AddMetadata {
			if err := ff.EmbedMetadata(ctx, finalPath, info); err != nil {
				return err
			}
		}
		if len(pipe.Steps) > 0 {
			updated, err := pipe.Execute(ctx, finalPath, info)
			if err != nil {
				return err
			}
			finalPath = updated
		}
	}

	if o.WriteSubs && len(info.Subtitles) > 0 {
		downloadSubtitles(ctx, dl, info, finalPath, o.SubLangs, o.ConvertSubs, o.Silent)
	}
	if o.WriteThumbnail && info.Thumbnail != "" {
		thumbExt := filepath.Ext(info.Thumbnail)
		if thumbExt == "" || len(thumbExt) > 5 {
			thumbExt = ".jpg"
		}
		thumbPath := strings.TrimSuffix(finalPath, filepath.Ext(finalPath)) + thumbExt
		if _, err := dl.DownloadContext(ctx, info.Thumbnail, thumbPath, nil, nil); err == nil && !o.Silent {
			fmt.Printf("[превью] сохранено: %s\n", thumbPath)
		}
	}

	if archive != nil && !o.SkipDownload {
		_ = archive.Record(info.Extractor, info.ID)
	}
	return nil
}

func downloadStream(ctx context.Context, dl *downloader.Downloader, f *model.Format, dest, extTool string, progress downloader.ProgressFn) (int64, error) {
	if extTool != "" {
		ext := downloader.NewExternal(extTool, nil)
		return ext.DownloadFile(ctx, f.URL, dest, &downloader.DownloadOpts{
			Headers:   f.HTTPHeaders,
			RateLimit: dl.RateLimit,
		})
	}
	switch strings.ToLower(f.Protocol) {
	case "rtmp", "rtmpe", "rtmpt", "rtmps":
		return dl.DownloadRTMP(ctx, f.URL, dest, nil)
	case "f4m":
		return dl.DownloadF4M(ctx, f.URL, dest, f.HTTPHeaders, progress)
	case "ws", "wss", "websocket":
		return dl.DownloadWebSocket(ctx, f.URL, dest, f.HTTPHeaders, progress)
	}
	switch downloader.DetectProtocol(f.URL, f.Protocol) {
	case "m3u8":
		return dl.DownloadHLS(ctx, f.URL, dest, f.HTTPHeaders, progress)
	case "dash":
		return dl.DownloadDASH(ctx, f.URL, dest, f.HTTPHeaders, progress)
	default:
		return dl.DownloadContext(ctx, f.URL, dest, f.HTTPHeaders, progress)
	}
}

func downloadSubtitles(ctx context.Context, dl *downloader.Downloader, info *model.VideoInfo, mediaPath, langsSpec, convertFmt string, silent bool) {
	wantAll := strings.EqualFold(strings.TrimSpace(langsSpec), "all")
	wanted := map[string]bool{}
	for _, l := range strings.Split(langsSpec, ",") {
		if l = strings.ToLower(strings.TrimSpace(l)); l != "" {
			wanted[l] = true
		}
	}
	base := strings.TrimSuffix(mediaPath, filepath.Ext(mediaPath))
	for _, sub := range info.Subtitles {
		lang := strings.ToLower(sub.Lang)
		prefix := lang
		if idx := strings.IndexAny(lang, "-_"); idx > 0 {
			prefix = lang[:idx]
		}
		if !wantAll && !wanted[lang] && !wanted[prefix] {
			continue
		}
		ext := sub.Ext
		if ext == "" {
			ext = "vtt"
		}
		dest := fmt.Sprintf("%s.%s.%s", base, sub.Lang, ext)
		if _, err := dl.DownloadContext(ctx, sub.URL, dest, nil, nil); err == nil {
			if strings.EqualFold(convertFmt, "srt") && strings.EqualFold(ext, "vtt") {
				if raw, rerr := os.ReadFile(dest); rerr == nil {
					srtPath := fmt.Sprintf("%s.%s.srt", base, sub.Lang)
					if werr := os.WriteFile(srtPath, []byte(webvtt.ToSRT(string(raw))), 0o644); werr == nil {
						_ = os.Remove(dest)
						dest = srtPath
					}
				}
			}
			if !silent {
				fmt.Printf("[субтитры] %s → %s\n", sub.Lang, dest)
			}
		}
	}
}
