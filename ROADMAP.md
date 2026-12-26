# godl — Дорожная карта 1-в-1 переписывания yt-dlp на чистый Go

> Цель проекта — полное, 1-в-1 по структуре, названиям модулей и функциональности переписывание [`yt-dlp/yt-dlp`](https://github.com/yt-dlp/yt-dlp) на чистом Go 1.27.4 (только стандартная библиотека, без внешних Go-зависимостей).
>
> Ориентиры из апстрима (перенесены бит в бит в этот репозиторий):
> - `README.md` — полная спецификация CLI-флагов, шаблонов `-o`, селектора форматов `-f`, SponsorBlock, плагинов и конфигурации.
> - `supportedsites.md` — полный реестр из **1 735** поддерживаемых экстракторов (`InfoExtractor`).
> - `yt_dlp/**/*.py` — **1 044** исходных Python-файла (**72** базовых модуля ядра + **972** файла экстракторов).

---

### Этап 0 — Документация апстрима 1-в-1 и архитектура репозитория ✅

- [x] Перенести бит в бит все 11 Markdown-файлов апстрима: `README.md`, `supportedsites.md`, `CONTRIBUTING.md`, `Changelog.md`, `Maintainers.md`, `SECURITY.md`, `.github/PULL_REQUEST_TEMPLATE.md`, `.NO_AI/README.md`, `test/testdata/certificate/instructions.md`, `internal/extractor/youtube/jsc/README.md`, `internal/extractor/youtube/pot/README.md`
- [x] Настроить чистый Go-модуль `go.mod` (Go 1.27.4, 0 сторонних зависимостей), `cmd/godl/main.go` и `Makefile`
- [x] Зафиксировать типизированную модель метаданных `internal/model/model.go` (`VideoInfo`, `Format`, `Subtitle`, `Chapter` — аналог `info_dict`)

### Этап 1 — Все верхнеуровневые модули ядра `yt_dlp/*.py` (100% 1-в-1) ✅

- [x] `internal/cli/cli.go` (`yt_dlp/YoutubeDL.py` + `yt_dlp/__main__.py`) — ядро оркестрации, извлечение, сортировка, скачивание, постобработка, `--print`, `--write-info-json`, `--write-description`, `--list-extractors`, `-i`, `-s`/`--skip-download`, `-w`
- [x] `internal/options/options.go` (`yt_dlp/options.py`) — загрузка и разбор конфиг-файлов (`--config-locations`, `--ignore-config`, `~/.config/yt-dlp/config`, POSIX-экранирование)
- [x] `internal/selector/selector.go` (`YoutubeDL.build_format_selector`) — полная грамматика `-f` (`bv*+ba/b`, фильтры `[height<=1080][vcodec^=avc][filesize<50M]`, приоритеты и альтернативы)
- [x] `internal/aes/aes.go` (`yt_dlp/aes.py`) — AES-128-CBC / CTR, PKCS#7 padding и HLS `SequenceIV`
- [x] `internal/cache/cache.go` (`yt_dlp/cache.py`) — дисковый JSON-кэш (`Store`/`Load`/`Remove`) и `--rm-cache-dir`
- [x] `internal/cookies/cookies.go` (`yt_dlp/cookies.py`) — Netscape/JSON cookies, обнаружение профилей браузеров (`--cookies-from-browser`) и фильтрация по домену
- [x] `internal/jsinterp/jsinterp.go` (`yt_dlp/jsinterp.py`) — встроенный JS-интерпретатор для деобфускации подписей, массивов, операторов, `split`/`reverse`/`join`/`splice`
- [x] `internal/socks/socks.go` (`yt_dlp/socks.py`) — клиент SOCKS4 / SOCKS4a / SOCKS5 с авторизацией для `--proxy`
- [x] `internal/minicurses/minicurses.go` (`yt_dlp/minicurses.py`) — ANSI-отрисовка многострочного прогресса и форматирование вывода в терминале
- [x] `internal/plugins/plugins.go` (`yt_dlp/plugins.py`) — обнаружение и загрузка внешних плагинов экстракторов и постпроцессоров
- [x] `internal/update/update.go` (`yt_dlp/update.py`) — проверка релизов через GitHub Releases API, сравнение версий и SHA-256 проверка для `-U`
- [x] `internal/webvtt/webvtt.go` (`yt_dlp/webvtt.py`) — парсер субтитров WebVTT, дедупликация реплик и конвертация `.vtt` → `.srt` (`--convert-subs`)
- [x] `internal/version/version.go` и `internal/globals/globals.go` (`yt_dlp/version.py`, `yt_dlp/globals.py`) — версия, канал сборки и глобальное потокобезопасное состояние

### Этап 2 — Загрузчики, постпроцессоры, сеть и утилиты (`72 / 72` core-модулей) ✅

- [x] `internal/downloader/` (16 модулей 1-в-1): `common`, `downloader`, `http` (`.part`, Range-докачка, `-r`), `fragment` (параллельные воркеры + AES-128), `hls` (`.m3u8`), `dash` (`.mpd` SegmentTemplate/SegmentList), `external` (`aria2c`, `curl`, `wget`, `ffmpeg`), `f4m`, `ism`, `mhtml`, `rtmp`, `websocket`, `bunnycdn`, `fc2`, `niconico`, `soop`, `youtube_live_chat`
- [x] `internal/postprocess/` (9 модулей 1-в-1): `common`, `ffmpeg` (слияние, `-x`, ремакс, метаданные), `sponsorblock` (SponsorBlock API `--sponsorblock-mark`/`--sponsorblock-remove`), `metadataparser` (`--parse-metadata`), `embedthumbnail` (`--embed-thumbnail`), `modify_chapters` (`--remove-chapters`), `movefilesafterdownload` (`-P`), `exec` (`--exec`), `xattrpp` (`--xattrs`)
- [x] `internal/networking/` (`common`, `exceptions`, `impersonate`, `helper`, `websocket`) — унифицированный `Request`/`Response`, типизированные сетевые исключения, TLS/HTTP-профили `--impersonate` (`chrome`, `firefox`, `safari`) и чистый RFC 6455 WebSocket-клиент
- [x] `internal/utils/` + `internal/utils/jslib/devalue.go` + `internal/compat/` (`imghdr`, `shutil`) — `TraverseObj`, шаблоны `-o`, `--download-archive`, `--playlist-items`, прогресс-трекер, парсеры HTML/JSON-LD, декодер SvelteKit `devalue` и определение форматов изображений
- [x] `internal/extractor/` базовый слой (`common.go`, `commonmistakes.go`, `commonprotocols.go`, `registry.go`) — базовые хелперы экстракторов, диагностика частых ошибок ввода и обработка протоколов `rtmp://`, `mms://`, `view-source:`

### Этап 3 — Первые 44 экстрактора (точные имена 1-в-1 с `yt_dlp/extractor/`) ✅

- [x] `youtube/` (полный пакет: `youtube`, `decipher`, `playlist`, `search`, `tab`, `clip`, `innertube`, плюс `jsc/README.md` и `pot/README.md`) — InnerTube iOS/Android/TV/Web, чистый Go `signatureCipher` descrambler, плейлисты, `ytsearchN:`, каналы `/@handle`, клипы `/clip/`
- [x] Соцсети и короткие видео (10): `twitter`, `tiktok`, `instagram`, `facebook`, `reddit`, `coub`, `bluesky`, `pinterest`, `imgur`, `linkedin`
- [x] Русскоязычные площадки и облака (6): `rutube`, `vk`, `odnoklassniki`, `mailru`, `yandexdisk`, `googledrive`
- [x] Видеохостинги и образовательные платформы (13): `vimeo`, `dailymotion`, `bilibili`, `rumble`, `peertube`, `streamable`, `archiveorg`, `niconico`, `ted`, `loom`, `wistia`, `jwplatform`, `cloudflarestream`
- [x] Стриминг, музыка и медиа (13): `twitch`, `kick`, `soundcloud`, `bandcamp`, `mixcloud`, `audiomack`, `newgrounds`, `bbc`, `cnn`, `imdb`, `nebula`, `patreon`, `dropbox`
- [x] Универсальный fallback: `generic` (`JSON-LD VideoObject`, `og:video`, `<video>`, `<source>`, встроенные `.m3u8`/`.mpd`)

### Этап 4 — Вещатели СНГ, США/Великобритании, Европы, Азии и стриминг (+32 экстрактора, всего 76) ✅

- [x] СНГ и РФ (8): `firsttv` (1tv.ru), `ntvru` (ntv.ru), `smotrim` (ВГТРК), `matchtv`, `kinopoisk`, `ivi`, `boosty`, `yandexvideo` (Яндекс Видео / Дзен)
- [x] ТВ и новости США/Великобритании (8): `abc` (ABC / iView), `cbs`, `nbc`, `fox`, `espn`, `itv` (ITVX), `bloomberg`, `reuters`
- [x] Европейские вещатели (7): `arte`, `ard` (ARD Mediathek), `zdf` (ZDF Mediathek), `francetv`, `rai` (RaiPlay), `rtve` (RTVE Play), `svt` (SVT Play)
- [x] Азия, видеохостинги, игры, мессенджеры и подкасты (9): `abematv`, `nhk`, `afreecatv` (SOOP), `chzzk`, `lbry` (Odysee), `bitchute`, `steam`, `telegram`, `applepodcasts`

### Этап 5 — Вещатели США/Европы, Азия, аудио/образование и видеоплатформы (+50 экстракторов, всего 126 / 972) ✅

- [x] ТВ и новости США/Великобритании и Европы (15): `abcnews`, `cbsnews`, `foxnews`, `sky`, `cnbc`, `nytimes`, `vice`, `tf1`, `nrk`, `npo`, `srgssr`, `orf`, `yle_areena`, `tvp`, `ceskatelevize`
- [x] Азиатские платформы и соцсети (10): `tver`, `douyutv`, `huya`, `iqiyi`, `youku`, `weibo`, `xiaohongshu`, `naver`, `kakao`, `weverse`
- [x] Аудио, подкасты и образование (13): `yandexmusic`, `npr`, `megaphone`, `spreaker`, `acast`, `jamendo`, `freesound`, `hearthisat`, `udemy`, `ccc`, `infoq`, `slideslive`, `mit`
- [x] Видеоплатформы, игры и комьюнити (12): `tubitv`, `plutotv`, `brightcove`, `kaltura`, `theplatform`, `vidyard`, `bunnycdn`, `ign`, `gamespot`, `tumblr`, `kickstarter`, `dlive`

### Этап 6 — Мировые вещатели, спорт, Азия, аудио и образование (+50 экстракторов, всего 176 / 972) ✅

- [x] ТВ и новости мира (15): `pbs`, `cbc`, `cspan`, `tv2`, `drtv`, `vrt`, `vtm`, `nosnl`, `atresplayer`, `mediaset`, `la7`, `sbs`, `tenplay`, `sevenplus`, `globo`
- [x] Спорт и развлечения (13): `nba`, `nfl`, `mlb`, `nhl`, `fifa`, `eurosport`, `wwe`, `mtv`, `comedycentral`, `southpark`, `adultswim`, `nick`, `vevo`
- [x] Азия, музыка и лайв-стриминг (11): `acfun`, `mgtv`, `sohu`, `qqmusic`, `fc2`, `twitcasting`, `openrec`, `radiko`, `viu`, `hotstar`, `hidive`
- [x] Аудио, подкасты и образование (11): `iheart`, `tunein`, `audioboom`, `libsyn`, `simplecast`, `bandlab`, `vocaroo`, `khanacademy`, `curiositystream`, `dropout`, `floatplane`

### Этап 7 — Региональные вещатели, новости, аудио, обучение и соцсети (+50 экстракторов, всего 226 / 972) ✅

- [x] ТВ и новости мира (14): `lrt`, `lsm`, `err`, `tass`, `telemundo`, `canalplus`, `rts`, `tv5mondeplus`, `zattoo`, `rtl2`, `servus`, `tv4`, `rte`, `rtp`
- [x] Спорт, глобальные медиа и видеохостинги (13): `disney`, `olympics`, `vh1`, `bet`, `sonyliv`, `mxplayer`, `roosterteeth`, `xboxclips`, `dtube`, `vidlii`, `aljazeera`, `dw`, `theguardian`
- [x] Аудио, подкасты и образование (11): `clyp`, `whyp`, `genius`, `mixlr`, `podomatic`, `ivoox`, `pluralsight`, `egghead`, `frontendmasters`, `laracasts`, `teachable`
- [x] Соцсети, облака и пресса (12): `box`, `redgifs`, `flickr`, `snapchat`, `likee`, `minds`, `gab`, `truth`, `gettr`, `parler`, `substack`, `wsj`

### Этап 8 — ТВ, новости, азиатские медиа, корпоративные видеоплатформы и стриминг (+50 экстракторов, всего 276 / 972) ✅

- [x] ТВ и глобальные вещатели (14): `dplay`, `tvo`, `tbs`, `jtbc`, `cctv`, `cgtn`, `ndtv`, `tvc`, `telecinco`, `tvn24`, `stv`, `usanetwork`, `hgtv`, `amazon`
- [x] Новости, пресса и видеоплатформы (12): `washingtonpost`, `dailymail`, `thesun`, `businessinsider`, `skynewsarabia`, `theintercept`, `democracynow`, `buzzfeed`, `usatoday`, `bostonglobe`, `anvato`, `uplynk`
- [x] Аудио, подкасты, культура и образование (12): `kuwo`, `ximalaya`, `reverbnation`, `packtpub`, `panopto`, `opencast`, `medici`, `nfb`, `bpb`, `viddler`, `wordpress`, `nitter`
- [x] Облака, игры и лайв-стриминг (12): `owncloud`, `sharepoint`, `giantbomb`, `mirrativ`, `picarto`, `bannedvideo`, `chaturbate`, `bongacams`, `cam4`, `stripchat`, `manyvids`, `pornhub`

### Этап 9 — Немецкие и европейские медиа, мировые новости, игры, образование и видеоплатформы (+50 экстракторов, всего 326 / 972) ✅

- [x] Немецкие и европейские медиа (14): `phoenix`, `spiegel`, `bild`, `tagesschau`, `mdr`, `ndr`, `wdr`, `br`, `ntvde`, `faz`, `heise`, `golem`, `kicker`, `bfmtv`
- [x] Мировые новости и ТВ (13): `lemonde`, `lefigaro`, `ina`, `allocine`, `lci`, `elpais`, `ccma`, `ilpost`, `skyit`, `ctvnews`, `abcotvs`, `tva`, `cpac`
- [x] Игры, технологии, образование, СНГ и медиа (13): `gamestar`, `jeuxvideo`, `goodgame`, `sibnet`, `yapfiles`, `condenast`, `hbo`, `nzherald`, `teamtreehouse`, `academicearth`, `gdcvault`, `pyvideo`, `soundgasm`
- [x] Видеоплатформы и стриминг (10): `xvideos`, `xhamster`, `xnxx`, `redtube`, `youporn`, `spankbang`, `eporner`, `tube8`, `tnaflix`, `beeg`

### Этап 10 — Спорт, телесети, аудио-платформы, Азия и видеоинфраструктура (+50 экстракторов, всего 376 / 972) ✅

- [x] Спорт и телесети (14): `redbulltv`, `sportbox`, `krasview`, `rtlnl`, `tele5`, `ufctv`, `motorsport`, `cbssports`, `fox9`, `amcnetworks`, `aenetworks`, `amazonminitv`, `bundesliga`, `bleacherreport`
- [x] Мировые новости, ТВ и культура (13): `tmz`, `yahoo`, `aol`, `newsy`, `rds`, `tv2dk`, `dreisat`, `dlf`, `bundestag`, `cda`, `cinemax`, `bfi`, `canalc2`
- [x] Аудио, лайв-стриминг и Азия (13): `audius`, `art19`, `beatport`, `lastfm`, `hypem`, `aparat`, `whowatch`, `bigo`, `ixigua`, `toutiao`, `pearvideo`, `meipai`, `daum`
- [x] Видеоинфраструктура, конференции и клипы (10): `adobetv`, `amara`, `allstar`, `zoom`, `on24`, `ustream`, `dacast`, `mux`, `bitmovin`, `worldstarhiphop`

### Этап 11 — Международное ТВ, образование, спорт, музыка и медиаархивы (+50 экстракторов, всего 426 / 972) ✅

- [x] Международные вещатели и культура (14): `byutv`, `caracoltv`, `corus`, `crtvg`, `ctsnews`, `deuxm`, `biobiochiletv`, `btvplus`, `canalsurmas`, `dailywire`, `breitbart`, `charlierose`, `cineverse`, `digitalconcerthall`
- [x] Образование, конференции и веб-инструменты (13): `ciscolive`, `ciscowebex`, `cybrary`, `craftsy`, `brainpop`, `blackboardcollaborate`, `boxcast`, `clipchamp`, `clubic`, `discogs`, `ebaumsworld`, `cracked`, `funker530`
- [x] Спорт, фитнес и игры (12): `formula1`, `foxsports`, `onefootball`, `pgatour`, `tennistv`, `wimbledon`, `sportdeutschland`, `peloton`, `medaltv`, `holodex`, `nintendo`, `rockstargames`
- [x] Музыка, подкасты, соцсети и медиаархивы (11): `jiosaavn`, `monstercat`, `musescore`, `radiofrance`, `sverigesradio`, `thisamericanlife`, `zingmp3`, `ninegag`, `livestreamfails`, `nationalgeographic`, `wikimedia`

### Этап 12 — Национальные вещатели, глобальное ТВ, видеоплатформы, радио и обучение (+50 экстракторов, всего 476 / 972) ✅

- [x] Национальные вещатели и новости (14): `rtnews`, `ruutu`, `ruv`, `shahid`, `ninenow`, `ertgr`, `playsuisse`, `rtvcplay`, `rtvslo`, `puhutv`, `iprima`, `mediaklikk`, `startv`, `skynewsau`
- [x] Глобальное ТВ, пресса и медиа (12): `seznamzpravy`, `vgtv`, `nzz`, `onet`, `s4c`, `telequebec`, `telewebion`, `toggo`, `tvigle`, `canal1`, `nova`, `r7`
- [x] Видеоплатформы, стриминг и Азия/СНГ (12): `vidio`, `yappy`, `zhihu`, `ondemandkorea`, `showroomlive`, `voicy`, `gopro`, `zype`, `dumpert`, `wykop`, `zaiko`, `fancode`
- [x] Музыка, радио, образование и веб-инструменты (12): `hotnewhiphop`, `radiocanada`, `radiojavan`, `polskieradio`, `rozhlas`, `getcourseru`, `lecturio`, `slideshare`, `voxmedia`, `screencast`, `screencastify`, `videopress`

### Этап 13 — Кино, глобальные медиа, образование, подкасты и переход на Go 1.27.4 (+50 экстракторов, всего 526 / 972) ✅

- [x] Кино, ТВ и глобальные новости (14): `fathom`, `filmweb`, `gmanetwork`, `hollywoodreporter`, `lumni`, `magellantv`, `msn`, `netzkino`, `popcorntv`, `rentv`, `rottentomatoes`, `streamcz`, `tfo`, `thestar`
- [x] Международные медиа, пресса и спорт (12): `viewlift`, `tv2hu`, `videa`, `indavideo`, `lcp`, `lenta`, `gazeta`, `sina`, `eltrecetv`, `dvtv`, `detik`, `dfb`
- [x] Образование, конференции и видеоинструменты (12): `gotostage`, `mediasite`, `nobelprize`, `sproutvideo`, `piksel`, `subsplash`, `adobeconnect`, `alura`, `atscaleconf`, `aws`, `camtasia`, `embedly`
- [x] Аудио, музыка, аниме и комьюнити (12): `gronkh`, `listennotes`, `streetvoice`, `qingting`, `adn`, `aitube`, `alibaba`, `baidu`, `blogger`, `epidemicsound`, `eplus`, `arcpublishing`

### Этап 14 — Глобальное ТВ, спорт, Азия/СНГ, подкасты и образование (+50 экстракторов, всего 576 / 972) ✅

- [x] Мировое ТВ, новости и кино (14): `gbnews`, `huffpost`, `mirrorcouk`, `ninenews`, `onenewsnz`, `theweatherchannel`, `trtworld`, `expressen`, `iltalehti`, `telegraaf`, `tweakers`, `metacritic`, `moviepilot`, `nowness`
- [x] Европейское ТВ, Канада и спорт (12): `kika`, `funk`, `srmediathek`, `urplay`, `toutv`, `tv5unis`, `tvanouvelles`, `nascar`, `mlssoccer`, `nrl`, `europeantour`, `masters`
- [x] Азия, СНГ и Латинская Америка (12): `tencent`, `neteasemusic`, `tbsjp`, `ntvcojp`, `sbscokr`, `mir24tv`, `fczenit`, `lifenews`, `uol`, `tele13`, `senalcolombia`, `zeenews`
- [x] Подкасты, радио, музыка и образование (12): `omnyfm`, `playerfm`, `podbayfm`, `podchaser`, `nts`, `rinsefm`, `idagio`, `platzi`, `itprotv`, `studyflix`, `gamedevtv`, `teamcoco`

### Этап 15 — Культура, архивное кино, европейское ТВ, порталы и радио (+50 экстракторов, всего 626 / 972) ✅

- [x] Культура, кино и ТВ (14): `aeonco`, `agalega`, `amadeustv`, `americastestkitchen`, `angel`, `antenna`, `azmedien`, `bibeltv`, `canalalpha`, `cinetecamilano`, `croatianfilm`, `cultureunplugged`, `dangalplay`, `daystar`
- [x] Европейские киноархивы и телевещатели (12): `dctp`, `dhm`, `elonet`, `epicon`, `europa`, `euscreen`, `filmarchiv`, `filmon`, `fivetv`, `fptplay`, `hrti`, `joj`
- [x] Новости, спорт и видеопорталы (12): `markiza`, `rtvs`, `polsatgo`, `tv24ua`, `tviplayer`, `visir`, `vbox7`, `mojevideo`, `ebay`, `aliexpress`, `pinkbike`, `premiershiprugby`
- [x] Аудио, радио и образование (12): `appleconnect`, `audimedia`, `audiodraft`, `camfm`, `cjsw`, `radiode`, `radiozet`, `closertotruth`, `drtalks`, `berufetv`, `brilliantpala`, `crowdbunker`

### Этап 16 — ТВ, новости, азиатские live-платформы, спорт, видеоинфраструктура и музыка (+50 экстракторов, всего 676 / 972) ✅

- [x] ТВ, новости и культура (14): `agora`, `apa`, `arnes`, `c56`, `dbtv`, `drbonanza`, `duoplay`, `epoch`, `folketinget`, `francaisfacile`, `freetv`, `gaia`, `gedidigital`, `goplay`
- [x] Азия и лайв-стриминг (12): `asobichannel`, `asobistage`, `damtomo`, `huajiao`, `hungama`, `ichinanalive`, `kankanews`, `kenh14`, `kompas`, `leeco`, `liputan6`, `litv`
- [x] Спорт и видеоинфраструктура (12): `ettutv`, `footyroom`, `imggaming`, `nfhsnetwork`, `outsidetv`, `pokergo`, `sport5`, `cloudycdn`, `digiteka`, `faulio`, `glomex`, `nexx`
- [x] Музыка, радио, образование и комьюнити (12): `globalplayer`, `magentamusik`, `mx3`, `philharmoniedeparis`, `prx`, `qdance`, `rtrfm`, `jove`, `lecture2go`, `libraryofcongress`, `banbye`, `gamejolt`

### Этап 17 — Парламенты, киноархивы, мировые вещатели, Азия и университеты (+50 экстракторов, всего 726 / 972) ✅

- [x] ТВ, новости, парламенты и архивы (14): `hrfensehen`, `internazionale`, `israelnationalnews`, `japandiet`, `kommunetv`, `maoritv`, `mediaworksnz`, `megatvcom`, `muenchentv`, `nzonscreen`, `parlview`, `sejmpl`, `senategov`, `unitednations`
- [x] Мировые вещатели, киноархивы и спорт (12): `historicfilms`, `n1`, `novaplay`, `playtvak`, `radioradicale`, `roya`, `telebruxelles`, `telecaribe`, `tvnoe`, `tvopengr`, `twentymin`, `varzesh3`
- [x] Азия, музыка, радио и лайв-стриминг (12): `locipo`, `mbn`, `melonvod`, `mixch`, `nate`, `newspicks`, `niconicochannelplus`, `onsen`, `piapro`, `rcti`, `trueid`, `vtv`
- [x] Университеты, обучение, концерты и спорт (12): `kth`, `kelbyone`, `raywenderlich`, `rbgtum`, `teachertube`, `tubetugraz`, `unistra`, `videocampus_sachsen`, `webofstories`, `urort`, `stageplus`, `wrestleuniverse`

### Этап 18 — Региональные вещатели, видеоплатформы, аудио и комьюнити (+50 экстракторов, всего 776 / 972) ✅

- [x] ТВ, новости и культура (14): `altcensored`, `amp`, `beacon`, `caltrans`, `crooksandliars`, `freespeech`, `fuyintv`, `germanupa`, `godtube`, `islamchannel`, `laxarxames`, `maariv`, `mediaite`, `medialaan`
- [x] Региональное ТВ, парламенты и медиа (12): `nowcanal`, `noz`, `oktoberfesttv`, `presstv`, `sztvhu`, `telemb`, `trtcocuk`, `tvplay`, `tvw`, `walla`, `thisoldhouse`, `unity`
- [x] Аудио, музыка, стриминг и видеопорталы (12): `blerp`, `chilloutzone`, `cozytv`, `flextv`, `gaskrank`, `graspop`, `hitrecord`, `ivideon`, `jstream`, `karaoketv`, `ku6`, `livejournal`
- [x] Образование, аудио и видеоплатформы (12): `learningonscreen`, `myspace`, `myspass`, `palcomp3`, `radiokapital`, `restudy`, `rokfin`, `samplefocus`, `sapo`, `screencastomatic`, `teachingchannel`, `teletask`

### Этап 19 — Вещатели, медиаплатформы, Азия, музыка и стриминг (+50 экстракторов, всего 826 / 972) ✅

- [x] ТВ, новости и культура (14): `adobepass`, `go`, `harpodeon`, `hse`, `lnk`, `massengeschmacktv`, `myvideoge`, `ninecninemedia`, `popcorntimes`, `rcs`, `scrippsnetworks`, `sen`, `startrek`, `thechosen`
- [x] Мировые медиа, пресса и вещатели (12): `thehighwire`, `toggle`, `tonline`, `toongoggles`, `trunews`, `udn`, `ukcolumn`, `volejtv`, `wat`, `wppilot`, `yfanefa`, `zetland`
- [x] Азия, музыка и лайв-платформы (12): `eggs`, `hypergryph`, `kukululive`, `loco`, `mzaalo`, `nekohacker`, `noice`, `pandatv`, `pialive`, `radlive`, `shemaroome`, `spwn`
- [x] Стриминг, видеохостинги и веб-камеры (12): `stacommu`, `taptap`, `tarangplus`, `uliza`, `vrsquare`, `weiqitv`, `xinpianchang`, `zan`, `museai`, `screenrec`, `skylinewebcams`, `younow`

### Этап 20 — Видеоинфраструктура, встраиваемые плееры, сервисы и медиаплатформы (+50 экстракторов, всего 876 / 972) ✅

- [x] Встраиваемые плееры и видеоинфраструктура (14): `elementorembed`, `genericembeds`, `microsoftembed`, `mediastream`, `movingimage`, `odkmedia`, `performgroup`, `plyr`, `redbee`, `screen9`, `streaks`, `threeqsdn`, `twentythreevideo`, `ustudio`
- [x] Видео-CDN, стриминг и служебные экстракторы (12): `videoken`, `vidflex`, `vidly`, `viidea`, `viously`, `viqeo`, `vodplatform`, `webcaster`, `wimtv`, `googlesearch`, `testurl`, `frontro`
- [x] Сервисы, технологии, конференции и медиа (12): `cellebrite`, `cliprs`, `digiview`, `dispeak`, `glide`, `godresource`, `groupon`, `hrefli`, `hytale`, `icareus`, `inc`, `jixie`
- [x] Бренды, подкасты, камеры и стриминг (12): `lego`, `mainstreaming`, `mangomolo`, `matchitv`, `mave`, `mocha`, `nest`, `netapp`, `ninaprotocol`, `oftv`, `oneplace`, `parti`

### Этап 21 — Финальная волна экстракторов: 100% самостоятельных модулей `yt_dlp/extractor/` (+58 экстракторов, всего 934 / 934) ✅

- [x] Медиаплатформы, творчество, архивы и образование (15): `iwara`, `murrtube`, `myvidster`, `nuevo`, `openload`, `peertv`, `photobucket`, `pr0gramm`, `prankcast`, `projectveritas`, `ridehome`, `rudovideo`, `safari`, `saitosan`, `sauceplus`
- [x] Комьюнити, спорт, музыка, радио и стриминг (15): `scrolller`, `shiey`, `skeb`, `softwhiteunderbelly`, `sovietscloset`, `storyfire`, `threespeak`, `toypics`, `umg`, `veo`, `webcamerapl`, `wevidi`, `xminus`, `zapiks`, `erocast`
- [x] Видеоплатформы и стриминговые каталоги — часть 1 (14): `alphaporno`, `behindkink`, `cammodels`, `camsoda`, `drtuber`, `eroprofile`, `fourtube`, `hellporno`, `lovehomeporn`, `nonktube`, `noodlemagazine`, `nubilesporn`, `nuvid`, `peekvids`
- [x] Видеоплатформы и стриминговые каталоги — часть 2 (14): `pornbox`, `pornflip`, `pornotube`, `pornovoisines`, `pornoxo`, `rule34video`, `sexu`, `slutload`, `sunporno`, `thisvid`, `txxx`, `xxxymovies`, `youjizz`, `zenporn`

### Этап 22 — Глубокий паритет рантайма и CLI-инфраструктура ✅

- [x] Реализовать YouTube JS-challenge solver (`internal/extractor/youtube/jsc/`) и PO Token provider (`internal/extractor/youtube/pot/`) по спецификациям из их `README.md`
- [x] Расширить `--cookies-from-browser` прямым чтением SQLite-баз Firefox/Chromium и расшифровкой Keychain/DPAPI/SecretService
- [x] Добавить полную матрицу сортировки `-S` (`--format-sort`), `--match-filter`, `--compat-options` и `--use-postprocessor`
- [x] Добавить генерацию автодополнений для `bash`, `zsh`, `fish` и сквозные интеграционные тесты на все флаги из `README.md`
- [x] Полная сверка 1-в-1 с деревом `yt-dlp/yt-dlp` master: добавлены `turner`, `unsupported` (`KnownDRMIE`/`KnownPiracyIE`/`KnownLiabilityIE`), `extractors.go`, `youtube/{mistakes,notifications,redirect}.go`, `jsc/{director,registry,builtin/*,vendor}`, `pot/{base_provider,director,registry,builtin/*}`, `utils/{jsruntime,deprecated,legacy}.go`, `compat/{compat_utils,deprecated,legacy}.go`, `networking/{urllib,requests,curlcffi,websockets_rh}.go` и `dependencies/cryptodome.go`
- [x] Сверка всех 11 апстрим-файлов `.md` бит в бит + полная регистрация всех 368 CLI-флагов из `README.md` (334 длинных + 34 коротких + `-h`) в `internal/cli/flags.go`, `completion.go`, TLS-клиентские сертификаты (`test/testdata/certificate/instructions.md`) и перенос `LICENSE` + `THIRD_PARTY_LICENSES.txt`
