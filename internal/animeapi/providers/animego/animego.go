package animego

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/animego/parser"
	httpkit "github.com/OMRIFIJI/anicli-ru/internal/httpkit"
	"github.com/OMRIFIJI/anicli-ru/internal/logger"
)

type AnimeGoClient struct {
	http     *httpkit.HttpClient
	urlBuild urlBuilder
}

func NewAnimeGoClient(fullDomain string) *AnimeGoClient {
	a := &AnimeGoClient{}
	a.http = httpkit.NewHttpClient(
		map[string]string{
			"User-Agent":       "Mozilla/5.0 (X11; Linux x86_64; rv:131.0) Gecko/20100101 Firefox/131.0",
			"Referer":          fmt.Sprintf("https://%s", fullDomain),
			"X-Requested-With": "XMLHttpRequest",
			"Accept-Language":  "en-US,en;q=0.5",
		},
		httpkit.WithRetries(2),
		httpkit.WithRetryDelay(3),
	)
	a.urlBuild = newUrlBuilder(fullDomain)
	return a
}

func (a *AnimeGoClient) GetAnimesByTitle(title string) ([]models.Anime, error) {
	title = strings.TrimSpace(title)

	url := a.urlBuild.searchByTitle(title)
	res, err := a.http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	animes, err := parser.ParseAnimes(res.Body, a.urlBuild.base)
	if err != nil {
		logger.ErrorLog.Printf("Ошибка парсинга HTML. %s\n", err)
		return nil, err
	}

	if len(animes) == 0 {
		return nil, nil
	}

	var wg sync.WaitGroup

	for i := 0; i < len(animes); i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			a.getEpsInfo(&animes[i])
		}(i)
	}
	wg.Wait()

	var animesAvailable []models.Anime
	for _, anime := range animes {
		if anime != nil {
			animesAvailable = append(animesAvailable, *anime)
		}
	}

	return animesAvailable, nil
}

func (a *AnimeGoClient) getEpsInfo(anime **models.Anime) {
	if err := a.getMediaStatus(*anime); err != nil {
		logger.WarnLog.Printf("Ошибка обработки %s. %s\n", (*anime).Title, err)
		*anime = nil
		return
	}

	if err := a.getEpIds(*anime); err != nil {
		logger.WarnLog.Printf("Ошибка обработки %s. %s\n", (*anime).Title, err)
		*anime = nil
		return
	}

	(*anime).EpCtx.AiredEpCount = len((*anime).EpCtx.Eps)
}

func (a *AnimeGoClient) getMediaStatus(anime *models.Anime) error {
	url := a.urlBuild.animeByUname(anime.Uname)
	res, err := a.http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	airedEpCount, totalEpCount, mediaType, err := parser.ParseMediaStatus(res.Body)
	if mediaType == "фильм" {
		anime.MediaType = mediaType
		anime.EpCtx.TotalEpCount = 1
		anime.EpCtx.AiredEpCount = 1
		return nil
	}

	if err != nil {
		return fmt.Errorf("ошибка обработки медиа информации %s %s", anime.Title, err)
	}

	anime.EpCtx.AiredEpCount = airedEpCount
	anime.EpCtx.TotalEpCount = totalEpCount
	anime.MediaType = mediaType

	return nil
}

func (a *AnimeGoClient) getEpIds(anime *models.Anime) error {
	url := a.urlBuild.animeById(anime.Id, 0)
	res, err := a.http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	epIdMap, pageCount, err := parser.ParseEpPage(res.Body)
	if err != nil {
		return err
	}
	for page := 1; page < pageCount; page++ {
		res, err := a.http.Get(a.urlBuild.animeById(anime.Id, page))
		if err != nil {
			return err
		}
		pageIDs, _, parseErr := parser.ParseEpPage(res.Body)
		res.Body.Close()
		if parseErr != nil {
			return parseErr
		}
		for number, id := range pageIDs {
			epIdMap[number] = id
		}
	}

	anime.EpCtx.Eps = make(map[int]models.Episode, len(epIdMap))
	for key, val := range epIdMap {
		anime.EpCtx.Eps[key] = models.Episode{
			Id: val,
		}
	}

	return nil
}

func (a *AnimeGoClient) SetAllEmbedLinks(anime *models.Anime) error {
	return nil
}

func (a *AnimeGoClient) SetEmbedLinks(anime *models.Anime, ep *models.Episode) error {
	epIdStr := strconv.Itoa(ep.Id)
	url := a.urlBuild.epById(epIdStr)

	res, err := a.http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	embedLinks, err := parser.ParseEmbedLinks(res.Body)
	if err != nil {
		return err
	}
	if len(embedLinks) == 0 {
		return errors.New("нет доступных ссылок на выбранный эпизод")
	}
	ep.EmbedLinks = embedLinks

	return nil
}

func (a *AnimeGoClient) PrepareSavedAnime(anime *models.Anime) error {
	if err := a.getMediaStatus(anime); err != nil {
		return err
	}

	if err := a.getEpIds(anime); err != nil {
		return err
	}
	anime.EpCtx.AiredEpCount = len(anime.EpCtx.Eps)

	return nil
}
