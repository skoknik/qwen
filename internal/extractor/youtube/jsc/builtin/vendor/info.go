// Package vendor — 1-to-1 реализация yt_dlp/extractor/youtube/jsc/_builtin/vendor/_info.py:
// версия и SHA-512 хэши официальных скриптов yt.solver.* из апстрима yt-dlp.
package vendor

// VERSION — версия пакета скриптов yt.solver (синхронизировано с _info.py).
const VERSION = "0.9.0"

// HASHES — эталонные SHA-512 хэши скриптов yt.solver.* для проверки целостности.
var HASHES = map[string]string{
	"yt.solver.bun.lib.js":  "cac69fd5f913f6ba0cae407d10f1e25f82cc118cf59effc8cfa5009598b50d224dfafc5f16c7e76a09a2403e5de841c653f77189aade085ed05f171352eaa159",
	"yt.solver.core.js":     "740a88b77021cba4cedc1f165bed01975a6a4697708aca26f1e53ccb4a109b5880411d519947545e36fde2c44e8d038c2d301168786aadedbfc95b63d1471320",
	"yt.solver.core.min.js": "cd871f794977551e678f0a4ab4be2200210ebdc6a577778c66ffc93b890ed95ace74f4c861d308e8624fd53330bb658ef2a593b2c84a636bab2bfa945ceb9ac2",
	"yt.solver.deno.lib.js": "0f4b14c4556ad558145592c04ef6c329d6446471b27b057182e486af373bf54ec335cb904530307a1b4770e0208c8b77942402ce720005380d0764eb2157ff7a",
	"yt.solver.lib.js":      "9ccec489b15a286808491568d23cce0c78c311116acd53bcff6494fa3e504b93252a5b6befb7dfebaa2e28034a0aed6a5bf6ba20c9443f433f71e3e72d352aee",
	"yt.solver.lib.min.js":  "598d95a352b2dbdd2717ae55345ecb3518a1477dcec6793146871981c499bafe2febc192374db02084c9be17b6f79be63d77ce5bf891ea05a621b7f4c8a7fbbb",
}
