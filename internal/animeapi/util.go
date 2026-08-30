package animeapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/anilib"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/anilibria"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/animego"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/yummyanime"
)

const gistMirrorsUrl = "https://gist.githubusercontent.com/OMRIFIJI/aacb12102b3aff21c37d5273f2b76fa0/raw/anicli-ru-mirrors.csv"

var providerMirrors = map[string][]string{
	"animego":    {"animego.me", "v2.animego.bz", "animego.one"},
	"yummyanime": {"old.yummyani.me", "yummy-anime.ru", "yummyanime.tv"},
	"anilib":     {"api.cdnlibs.org", "api2.mangalib.me"},
	"anilibria":  {"anilibria.top/api/v1"},
}

func sortBySearchPos(animes []models.Anime) {
	sort.Slice(animes, func(i, j int) bool {
		return animes[i].SearchPos <= animes[j].SearchPos
	})
}

func SyncedDomainMap() (map[string]string, error) {
	providersWithParsers := providers.GetProviders()
	candidates := make(map[string][]string, len(providerMirrors))
	for provider, mirrors := range providerMirrors {
		candidates[provider] = append([]string(nil), mirrors...)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	if res, err := client.Get(gistMirrorsUrl); err == nil {
		if res.StatusCode == http.StatusOK {
			records, readErr := csv.NewReader(res.Body).ReadAll()
			if readErr == nil {
				for _, providerData := range records {
					if len(providerData) < 2 {
						continue
					}
					name, domain := providerData[0], strings.TrimSpace(providerData[1])
					if slices.Contains(providersWithParsers, name) && domain != "" {
						candidates[name] = appendUnique(candidates[name], domain)
					}
				}
			}
		}
		res.Body.Close()
	}

	domainMap := make(map[string]string, len(candidates))
	var mu sync.Mutex
	var wg sync.WaitGroup
	for provider, mirrors := range candidates {
		provider, mirrors := provider, mirrors
		wg.Add(1)
		go func(provider string, mirrors []string) {
			defer wg.Done()
			for _, domain := range mirrors {
				if !probeProvider(client, provider, domain) {
					continue
				}
				mu.Lock()
				domainMap[provider] = domain
				mu.Unlock()
				return
			}
		}(provider, mirrors)
	}
	wg.Wait()

	// Keep providers enabled even when a root endpoint cannot be probed locally.
	for provider, mirrors := range candidates {
		if _, ok := domainMap[provider]; !ok && len(mirrors) != 0 {
			domainMap[provider] = mirrors[0]
		}
	}

	return domainMap, nil
}

func probeProvider(client *http.Client, provider, domain string) bool {
	query := url.QueryEscape("naruto")
	var endpoint string
	switch provider {
	case "animego":
		endpoint = "https://" + domain + "/search/anime?q=" + query
	case "yummyanime":
		endpoint = "https://" + domain + "/api/search?q=" + query + "&limit=1&offset=0"
	case "anilib":
		endpoint = "https://" + domain + "/api/anime?q=" + query
	case "anilibria":
		endpoint = "https://" + domain + "/app/search/releases?query=" + query
	default:
		return false
	}
	res, err := client.Get(endpoint)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if err != nil || len(body) == 0 {
		return false
	}
	if provider == "animego" {
		return strings.Contains(string(body), "/anime/")
	}
	var decoded any
	return json.Unmarshal(body, &decoded) == nil
}

func appendUnique(domains []string, domain string) []string {
	for _, candidate := range domains {
		if candidate == domain {
			return domains
		}
	}
	return append(domains, domain)
}

func newAnimeParserByName(name, fullDomain string) (animeParser, error) {
	switch name {
	case "animego":
		return animego.NewAnimeGoClient(fullDomain), nil
	case "yummyanime":
		return yummyanime.NewYummyAnimeClient(fullDomain), nil
	case "anilib":
		return anilib.NewAniLibClient(fullDomain), nil
	case anilibria.ProviderName:
		return anilibria.NewAniLibriaClient(fullDomain), nil
	}
	return nil, fmt.Errorf("парсер %s не существует, проверьте конфиг", name)
}
