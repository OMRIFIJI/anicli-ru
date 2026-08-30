package anilibria

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/providers/anilibria/parser"
	httpkit "github.com/OMRIFIJI/anicli-ru/internal/httpkit"
)

const (
	ProviderName = "anilibria"
	dubName      = "AniLibria"
)

type AniLibriaClient struct {
	http     *httpkit.HttpClient
	urlBuild urlBuilder
}

func NewAniLibriaClient(fullDomain string) *AniLibriaClient {
	client := &AniLibriaClient{
		http: httpkit.NewHttpClient(
			map[string]string{
				"Accept":          "application/json",
				"Accept-Language": "ru-RU,ru;q=0.8",
			},
			httpkit.WithRetries(2),
			httpkit.WithRetryDelay(1),
			httpkit.WithTimeout(10),
		),
		urlBuild: newURLBuilder(fullDomain),
	}
	return client
}

func (a *AniLibriaClient) GetAnimesByTitle(title string) ([]models.Anime, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, nil
	}

	res, err := a.http.Get(a.urlBuild.searchByTitle(title))
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	releases, err := parser.ParseReleases(res.Body)
	if err != nil {
		return nil, err
	}

	animes := make([]models.Anime, 0, len(releases))
	for i, release := range releases {
		detail, err := a.getRelease(release.ID)
		if err != nil {
			continue
		}
		anime := animeFromRelease(detail, i)
		if len(anime.EpCtx.Eps) != 0 {
			animes = append(animes, anime)
		}
	}
	return animes, nil
}

func (a *AniLibriaClient) SetAllEmbedLinks(anime *models.Anime) error {
	if len(anime.EpCtx.Eps) != 0 && episodesHaveLinks(anime.EpCtx.Eps) {
		return nil
	}
	return a.fillRelease(anime)
}

func (a *AniLibriaClient) SetEmbedLinks(anime *models.Anime, ep *models.Episode) error {
	if len(ep.EmbedLinks) != 0 {
		return nil
	}
	episodeKey := anime.EpCtx.Cur
	if episodeKey == 0 {
		for key, candidate := range anime.EpCtx.Eps {
			if candidate.Id == ep.Id {
				episodeKey = key
				break
			}
		}
	}
	if err := a.fillRelease(anime); err != nil {
		return err
	}
	loaded, ok := anime.EpCtx.Eps[episodeKey]
	if !ok {
		return errors.New("выбранный эпизод отсутствует в ответе AniLibria")
	}
	if len(loaded.EmbedLinks) == 0 {
		return errors.New("нет доступных ссылок на выбранный эпизод")
	}
	*ep = loaded
	return nil
}

func (a *AniLibriaClient) PrepareSavedAnime(anime *models.Anime) error {
	return a.fillRelease(anime)
}

func (a *AniLibriaClient) fillRelease(anime *models.Anime) error {
	release, err := a.getRelease(anime.Id)
	if err != nil {
		return err
	}
	loaded := animeFromRelease(release, anime.SearchPos)
	current := anime.EpCtx.Cur
	anime.Uname = loaded.Uname
	anime.Title = loaded.Title
	anime.MediaType = loaded.MediaType
	anime.EpCtx = loaded.EpCtx
	anime.EpCtx.Cur = current
	return nil
}

func (a *AniLibriaClient) getRelease(id int) (parser.Release, error) {
	res, err := a.http.Get(a.urlBuild.releaseByID(id))
	if err != nil {
		return parser.Release{}, err
	}
	defer res.Body.Close()
	return parser.ParseRelease(res.Body)
}

func animeFromRelease(release parser.Release, searchPos int) models.Anime {
	sources := append([]parser.Episode(nil), release.Episodes...)
	sort.Slice(sources, func(i, j int) bool {
		return sources[i].Ordinal < sources[j].Ordinal
	})
	eps := make(map[int]models.Episode, len(sources))
	for _, source := range sources {
		directLinks := make(map[string]string)
		if source.HLS1080 != "" {
			directLinks[common.DirectPlayer1080] = source.HLS1080
		}
		if source.HLS720 != "" {
			directLinks[common.DirectPlayer720] = source.HLS720
		}
		if source.HLS480 != "" {
			directLinks[common.DirectPlayer480] = source.HLS480
		}
		links := make(models.EmbedLinks)
		if len(directLinks) != 0 {
			links[dubName] = directLinks
		}
		episodeNumber := len(eps) + 1
		eps[episodeNumber] = models.Episode{
			Id:         ordinalID(source.Ordinal),
			Number:     fmt.Sprintf("%g", source.Ordinal),
			EmbedLinks: links,
		}
	}

	total := len(eps)
	if release.EpisodesTotal != nil && *release.EpisodesTotal > total {
		total = *release.EpisodesTotal
	}
	mediaType := strings.ToLower(release.Type.Description)
	if release.Type.Value == "MOVIE" || strings.Contains(mediaType, "фильм") {
		mediaType = "фильм"
	}
	title := strings.TrimSpace(release.Name.Main)
	if title == "" {
		title = strings.TrimSpace(release.Name.English)
	}
	if title == "" {
		title = release.Alias
	}
	return models.Anime{
		Id:        release.ID,
		Uname:     release.Alias,
		Provider:  ProviderName,
		Title:     title,
		MediaType: mediaType,
		SearchPos: searchPos,
		EpCtx: models.EpisodesContext{
			Eps:          eps,
			AiredEpCount: len(eps),
			TotalEpCount: total,
		},
	}
}

func ordinalID(ordinal float64) int {
	return int(ordinal * 1000)
}

func episodesHaveLinks(eps map[int]models.Episode) bool {
	for _, ep := range eps {
		if len(ep.EmbedLinks) != 0 {
			return true
		}
	}
	return false
}
