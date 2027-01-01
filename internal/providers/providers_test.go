package providers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestProvidersRegistry(t *testing.T) {
	shikimori := Get("shikimori")
	if shikimori == nil {
		t.Fatalf("expected shikimori provider to be registered")
	}
	if shikimori.ID() != "shikimori" {
		t.Errorf("expected ID 'shikimori', got '%s'", shikimori.ID())
	}

	anilist := Get("anilist")
	if anilist == nil {
		t.Fatalf("expected anilist provider to be registered")
	}
	if anilist.ID() != "anilist" {
		t.Errorf("expected ID 'anilist', got '%s'", anilist.ID())
	}

	anidb := Get("anidb")
	if anidb == nil {
		t.Fatalf("expected anidb provider to be registered")
	}
	if anidb.ID() != "anidb" {
		t.Errorf("expected ID 'anidb', got '%s'", anidb.ID())
	}

	all := All()
	if len(all) < 3 {
		t.Errorf("expected at least 3 providers, got %d", len(all))
	}
}

func TestAniListProviderCached(t *testing.T) {
	cache := loadAniListCache()
	aniListCacheLock.Lock()
	cache.Entries["Test Show Season 2"] = CachedAniListInfo{
		TitleRomaji: "Test Show 2nd Season",
		TitleEn:     "Test Show Season 2",
		Season:      2,
		IsMovie:     false,
		IsSpecial:   false,
	}
	aniListCacheLock.Unlock()

	prov := Get("anilist")
	meta, err := prov.Search("Test Show Season 2", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.TitleRomaji != "Test Show 2nd Season" {
		t.Errorf("expected TitleRomaji 'Test Show 2nd Season', got '%s'", meta.TitleRomaji)
	}
	if meta.Season != 2 {
		t.Errorf("expected Season 2, got %d", meta.Season)
	}
}

func TestAniDBProviderCached(t *testing.T) {
	cache := loadAniDBCache()
	aniDBCacheLock.Lock()
	cache.Entries["Sousou no Frieren"] = CachedAniDBInfo{
		TitleRomaji: "Sousou no Frieren",
		TitleEn:     "Frieren: Beyond Journey's End",
		TitleRu:     "Провожающая в последний путь Фрирен",
		Season:      1,
		IsMovie:     false,
		IsSpecial:   false,
	}
	aniDBCacheLock.Unlock()

	prov := Get("anidb")
	meta, err := prov.Search("Sousou no Frieren", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.TitleRu != "Провожающая в последний путь Фрирен" {
		t.Errorf("expected Russian title, got '%s'", meta.TitleRu)
	}
}

func TestHTTPClient(t *testing.T) {
	c1 := GetHTTPClient("")
	if c1 == nil {
		t.Fatalf("expected valid client for empty proxy")
	}

	c2 := GetHTTPClient("socks5h://127.0.0.1:1080")
	if c2 == nil || c2.Transport == nil {
		t.Fatalf("expected configured transport for socks5h")
	}

	c3 := GetHTTPClient("http://127.0.0.1:8080")
	if c3 == nil || c3.Transport == nil {
		t.Fatalf("expected configured transport for http proxy")
	}
}

func TestShikimoriScoringBlackCloverMovie(t *testing.T) {
	// Инициализируем изолированный кэш Shikimori
	restore := SetShikimoriCacheForTest(map[string]CachedShikimoriInfo{
		"Black Clover Mahoutei no Ken": {
			Russian:   "Чёрный клевер: Меч короля магов",
			Romaji:    "Black Clover: Mahou Tei no Ken",
			Season:    1,
			IsMovie:   true,
			IsSpecial: false,
		},
	})
	defer restore()

	prov := Get("shikimori")
	meta, err := prov.Search("Black Clover Mahoutei no Ken", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.TitleRu != "Чёрный клевер: Меч короля магов" {
		t.Errorf("expected TitleRu 'Чёрный клевер: Меч короля магов', got '%s'", meta.TitleRu)
	}
	if meta.TitleRomaji != "Black Clover: Mahou Tei no Ken" {
		t.Errorf("expected TitleRomaji 'Black Clover: Mahou Tei no Ken', got '%s'", meta.TitleRomaji)
	}
	if !meta.IsMovie {
		t.Errorf("expected IsMovie to be true")
	}
}

func TestShikimoriFateZeroCached(t *testing.T) {
	restore := SetShikimoriCacheForTest(map[string]CachedShikimoriInfo{
		"Fate Zero": {
			Russian:   "Судьба/Начало",
			Romaji:    "Fate/Zero",
			ShowRu:    "Судьба/Начало",
			Season:    1,
			IsMovie:   false,
			IsSpecial: false,
		},
	})
	defer restore()

	prov := Get("shikimori")
	meta, err := prov.Search("Fate Zero", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.ShowTitleRu != "Судьба/Начало" {
		t.Errorf("expected ShowTitleRu 'Судьба/Начало', got '%s'", meta.ShowTitleRu)
	}
	if meta.Season != 1 {
		t.Errorf("expected Season 1, got %d", meta.Season)
	}
	if meta.IsMovie || meta.IsSpecial {
		t.Errorf("expected regular TV series, got movie=%v, special=%v", meta.IsMovie, meta.IsSpecial)
	}
}

func TestClearAllCachesAndStats(t *testing.T) {
	// Добавляем тестовые данные в кэш
	cache := loadAniListCache()
	aniListCacheLock.Lock()
	cache.Entries["Test AniList Title"] = CachedAniListInfo{
		TitleRomaji: "Test Title",
		Season:      1,
	}
	aniListCacheLock.Unlock()

	dbCache := loadAniDBCache()
	aniDBCacheLock.Lock()
	dbCache.Entries["Test AniDB Title"] = CachedAniDBInfo{
		TitleRomaji: "Test Title AniDB",
		Season:      1,
	}
	aniDBCacheLock.Unlock()

	shikiCache := loadShikimoriCache()
	shikimoriCacheLock.Lock()
	shikiCache.Translations["Test Shikimori Title"] = CachedShikimoriInfo{
		Russian: "Тестовое аниме",
		Season:  1,
	}
	shikimoriCacheLock.Unlock()

	stats := GetCacheStats()
	if stats.AniListCount < 1 || stats.AniDBCount < 1 || stats.ShikimoriCount < 1 {
		t.Errorf("expected cache stats to have at least 1 in each provider, got %+v", stats)
	}

	ClearAllCaches()

	statsAfter := GetCacheStats()
	if statsAfter.AniListCount != 0 || statsAfter.AniDBCount != 0 || statsAfter.ShikimoriCount != 0 {
		t.Errorf("expected all cache counts to be 0 after ClearAllCaches, got %+v", statsAfter)
	}
}

func TestShikimoriRejectsIrrelevantResults(t *testing.T) {
	// Создаем тестовый сервер, имитирующий реальную ситуацию из output.log:
	// На запрос "MASHLE 2" API Шикимори возвращает "Diamond no Ace" (Путь аса),
	// а на запрос "MASHLE" возвращает "Mashle" (Магия и мускулы).
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		q := r.URL.Query().Get("search")
		if r.URL.Path == "/api/animes" {
			if q == "MASHLE 2" {
				// Ложный результат из API
				w.Write([]byte(`[{"id":64505,"name":"Diamond no Ace: Act II Second Season Part 2","russian":"Путь аса: Акт II 2. Часть 2","kind":"tv"}]`))
				return
			}
			if q == "MASHLE" {
				w.Write([]byte(`[{"id":52211,"name":"Mashle","russian":"Магия и мускулы","kind":"tv"}]`))
				return
			}
		}
		if r.URL.Path == "/api/animes/52211/franchise" {
			w.Write([]byte(`{"links":[],"nodes":[{"id":52211,"name":"Магия и мускулы","kind":"tv"}]}`))
			return
		}
		w.Write([]byte(`[]`))
	}))
	defer ts.Close()

	oldHost := shikimoriHost
	shikimoriHost = ts.URL
	defer func() { shikimoriHost = oldHost }()

	// Очищаем кэш перед тестом
	ClearShikimoriCache()
	defer ClearShikimoriCache()

	prov := Get("shikimori")

	// 1. Проверяем, что ложный результат (Diamond no Ace) для "MASHLE 2" отсеивается и возвращается nil!
	metaIrrelevant, err := prov.Search("MASHLE 2", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metaIrrelevant != nil {
		t.Fatalf("expected nil for irrelevant query 'MASHLE 2', got %+v", metaIrrelevant)
	}

	// 2. Проверяем, что запрос "MASHLE" успешно находит "Магия и мускулы"
	metaMashle, err := prov.Search("MASHLE", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metaMashle == nil {
		t.Fatalf("expected valid metadata for 'MASHLE'")
	}
	if metaMashle.ShowTitleRu != "Магия и мускулы" {
		t.Errorf("expected ShowTitleRu 'Магия и мускулы', got '%s'", metaMashle.ShowTitleRu)
	}
	if metaMashle.TitleRomaji != "Mashle" {
		t.Errorf("expected TitleRomaji 'Mashle', got '%s'", metaMashle.TitleRomaji)
	}
}

func TestAniListRejectsHaoLieForMashle(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		var reqBody struct {
			Variables struct {
				Search string `json:"search"`
			} `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&reqBody)

		if reqBody.Variables.Search == "MASHLE 2" {
			// Симулируем выдачу AniList с левым тайтлом Hao×2+Lie×2
			resp := `{
				"data": {
					"Page": {
						"media": [
							{
								"id": 99999,
								"title": {
									"romaji": "Hao×2+Lie×2",
									"english": "Hao×2+Lie×2"
								},
								"format": "TV"
							}
						]
					}
				}
			}`
			w.Write([]byte(resp))
			return
		}

		if reqBody.Variables.Search == "MASHLE" {
			resp := `{
				"data": {
					"Page": {
						"media": [
							{
								"id": 151801,
								"title": {
									"romaji": "MASHLE",
									"english": "MASHLE: MAGIC AND MUSCLES"
								},
								"format": "TV"
							}
						]
					}
				}
			}`
			w.Write([]byte(resp))
			return
		}

		w.Write([]byte(`{"data":{"Page":{"media":[]}}}`))
	}))
	defer ts.Close()

	oldEndpoint := aniListEndpoint
	aniListEndpoint = ts.URL
	defer func() { aniListEndpoint = oldEndpoint }()

	ClearAniListCache()
	defer ClearAniListCache()

	prov := Get("anilist")

	// 1. Проверяем, что ложный результат "Hao×2+Lie×2" для "MASHLE 2" безусловно отсекается (nil)
	metaIrrelevant, err := prov.Search("MASHLE 2", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metaIrrelevant != nil {
		t.Fatalf("expected nil for irrelevant query 'MASHLE 2', got %+v", metaIrrelevant)
	}

	// 2. Проверяем, что fallback на "MASHLE" успешно находит настоящий MASHLE
	metaMashle, err := prov.Search("MASHLE", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if metaMashle == nil {
		t.Fatalf("expected valid metadata for 'MASHLE'")
	}
	if metaMashle.TitleRomaji != "MASHLE" {
		t.Errorf("expected TitleRomaji 'MASHLE', got '%s'", metaMashle.TitleRomaji)
	}
}

// Кандидаты Shikimori для запроса "Ore dake Level Up na Ken" (реальная выдача API).
// Второй сезон намеренно идёт первым: выбор не должен зависеть от порядка результатов.
const shikimoriSoloLevelingResults = `[
	{"id":58567,"name":"Ore dake Level Up na Ken Season 2: Arise from the Shadow","russian":"Поднятие уровня в одиночку 2: Восстаньте из тени","kind":"tv"},
	{"id":64546,"name":"Ore dake Level Up na Ken: Beyond the System","russian":"Поднятие уровня в одиночку: За гранью системы","kind":"movie"},
	{"id":58224,"name":"Ore dake Level Up na Ken: How to Get Stronger","russian":"Поднятие уровня в одиночку: Как стать сильнее","kind":"tv_special"},
	{"id":52299,"name":"Ore dake Level Up na Ken","russian":"Поднятие уровня в одиночку","kind":"tv"}
]`

func withTempShikimoriCache(t *testing.T) {
	t.Helper()
	oldFile := shikimoriCacheFile
	SetShikimoriCacheDir(t.TempDir())
	t.Cleanup(func() {
		shikimoriCacheLock.Lock()
		shikimoriCacheFile = oldFile
		shikimoriCacheInst = nil
		shikimoriCacheLock.Unlock()
	})
}

func withTempAniListCache(t *testing.T) {
	t.Helper()
	oldFile := aniListCacheFile
	SetAniListCacheDir(t.TempDir())
	t.Cleanup(func() {
		aniListCacheLock.Lock()
		aniListCacheFile = oldFile
		aniListCacheInst = nil
		aniListCacheLock.Unlock()
	})
}

func newSoloLevelingShikimoriServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/animes":
			w.Write([]byte(shikimoriSoloLevelingResults))
		case "/api/animes/52299/franchise":
			w.Write([]byte(`{"links":[],"nodes":[{"id":52299,"name":"Ore dake Level Up na Ken","russian":"Поднятие уровня в одиночку","kind":"tv"}]}`))
		case "/api/animes/58567/franchise":
			w.Write([]byte(`{"links":[{"id":1,"source_id":58567,"target_id":52299,"relation":"prequel"}],"nodes":[{"id":52299,"name":"Ore dake Level Up na Ken","russian":"Поднятие уровня в одиночку","kind":"tv"},{"id":58567,"name":"Ore dake Level Up na Ken Season 2: Arise from the Shadow","russian":"Поднятие уровня в одиночку 2: Восстаньте из тени","kind":"tv"}]}`))
		default:
			w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(ts.Close)

	oldHost := shikimoriHost
	shikimoriHost = ts.URL
	t.Cleanup(func() { shikimoriHost = oldHost })
	return ts
}

func TestShikimoriPrefersSeasonOneOverSequelForBaseQuery(t *testing.T) {
	newSoloLevelingShikimoriServer(t)
	withTempShikimoriCache(t)

	prov := Get("shikimori")
	meta, err := prov.Search("Ore dake Level Up na Ken", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.Season != 1 || meta.ID != 52299 {
		t.Fatalf("expected season 1 (id 52299), got season %d (id %d)", meta.Season, meta.ID)
	}
	if meta.TitleRomaji != "Ore dake Level Up na Ken" {
		t.Errorf("expected TitleRomaji 'Ore dake Level Up na Ken', got '%s'", meta.TitleRomaji)
	}
	if meta.ShowTitleRu != "Поднятие уровня в одиночку" {
		t.Errorf("expected ShowTitleRu 'Поднятие уровня в одиночку', got '%s'", meta.ShowTitleRu)
	}
}

func TestShikimoriStillPrefersExplicitSequelQuery(t *testing.T) {
	newSoloLevelingShikimoriServer(t)

	cases := []string{
		"Ore dake Level Up na Ken 2",
		"Ore dake Level Up na Ken BDRemux 2",
	}
	for _, query := range cases {
		withTempShikimoriCache(t)
		t.Run(query, func(t *testing.T) {
			prov := Get("shikimori")
			meta, err := prov.Search(query, "")
			if err != nil {
				t.Fatalf("Search failed: %v", err)
			}
			if meta == nil {
				t.Fatalf("expected metadata result")
			}
			if meta.Season != 2 || meta.ID != 58567 {
				t.Fatalf("expected season 2 (id 58567), got season %d (id %d)", meta.Season, meta.ID)
			}
		})
	}
}

const aniListSoloLevelingResponse = `{
	"data": {"Page": {"media": [
		{
			"id": 176496,
			"title": {"romaji": "Ore dake Level Up na Ken: Season 2 - Arise from the Shadow", "english": "Solo Leveling Season 2 -Arise from the Shadow-"},
			"format": "TV",
			"episodes": 13,
			"relations": {"edges": [{"relationType": "PREQUEL", "node": {"id": 151807, "format": "TV", "title": {"romaji": "Ore dake Level Up na Ken"}}}]}
		},
		{
			"id": 151807,
			"title": {"romaji": "Ore dake Level Up na Ken", "english": "Solo Leveling"},
			"format": "TV",
			"episodes": 12,
			"relations": {"edges": []}
		}
	]}}
}`

func newSoloLevelingAniListServer(t *testing.T) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(aniListSoloLevelingResponse))
	}))
	t.Cleanup(ts.Close)

	oldEndpoint := aniListEndpoint
	aniListEndpoint = ts.URL
	t.Cleanup(func() { aniListEndpoint = oldEndpoint })
	return ts
}

func TestAniListPrefersSeasonOneOverSequelForBaseQuery(t *testing.T) {
	newSoloLevelingAniListServer(t)
	withTempAniListCache(t)

	prov := Get("anilist")
	meta, err := prov.Search("Ore dake Level Up na Ken", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.Season != 1 {
		t.Fatalf("expected season 1, got season %d", meta.Season)
	}
	if meta.TitleRomaji != "Ore dake Level Up na Ken" {
		t.Errorf("expected TitleRomaji 'Ore dake Level Up na Ken', got '%s'", meta.TitleRomaji)
	}
}

func TestAniListStillPrefersExplicitSequelQuery(t *testing.T) {
	newSoloLevelingAniListServer(t)
	withTempAniListCache(t)

	prov := Get("anilist")
	meta, err := prov.Search("Ore dake Level Up na Ken 2", "")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if meta == nil {
		t.Fatalf("expected metadata result")
	}
	if meta.Season != 2 {
		t.Fatalf("expected season 2, got season %d", meta.Season)
	}
}

func TestLegacyShikimoriCacheIsResetAfterUpgrade(t *testing.T) {
	withTempShikimoriCache(t)
	dir := filepath.Dir(shikimoriCacheFile)

	legacy := `{"translations":{"Ore dake Level Up na Ken":{"id":58567,"russian":"Поднятие уровня в одиночку","romaji":"Ore dake Level Up na Ken Season 2: Arise from the Shadow","season":2,"is_movie":false,"is_special":false}}}`
	if err := os.WriteFile(shikimoriCacheFile, []byte(legacy), 0644); err != nil {
		t.Fatalf("write legacy cache: %v", err)
	}
	if got := GetShikimoriCacheCount(); got != 0 {
		t.Fatalf("expected legacy shikimori cache to be reset, got %d entries", got)
	}

	versioned := `{"version":2,"translations":{"X":{"russian":"Икс","season":1}}}`
	if err := os.WriteFile(filepath.Join(dir, "shikimori_cache.json"), []byte(versioned), 0644); err != nil {
		t.Fatalf("write versioned cache: %v", err)
	}
	shikimoriCacheLock.Lock()
	shikimoriCacheInst = nil
	shikimoriCacheLock.Unlock()
	if got := GetShikimoriCacheCount(); got != 1 {
		t.Fatalf("expected versioned shikimori cache to be loaded, got %d entries", got)
	}
}

func TestLegacyAniListCacheIsResetAfterUpgrade(t *testing.T) {
	withTempAniListCache(t)
	dir := filepath.Dir(aniListCacheFile)

	legacy := `{"entries":{"Ore dake Level Up na Ken":{"title_romaji":"Ore dake Level Up na Ken: Season 2 - Arise from the Shadow","season":2}}}`
	if err := os.WriteFile(aniListCacheFile, []byte(legacy), 0644); err != nil {
		t.Fatalf("write legacy cache: %v", err)
	}
	if got := GetAniListCacheCount(); got != 0 {
		t.Fatalf("expected legacy anilist cache to be reset, got %d entries", got)
	}

	versioned := `{"version":2,"entries":{"X":{"title_romaji":"X","season":1}}}`
	if err := os.WriteFile(filepath.Join(dir, "anilist_cache.json"), []byte(versioned), 0644); err != nil {
		t.Fatalf("write versioned cache: %v", err)
	}
	aniListCacheLock.Lock()
	aniListCacheInst = nil
	aniListCacheLock.Unlock()
	if got := GetAniListCacheCount(); got != 1 {
		t.Fatalf("expected versioned anilist cache to be loaded, got %d entries", got)
	}
}
