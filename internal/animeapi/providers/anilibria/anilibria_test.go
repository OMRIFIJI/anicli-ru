package anilibria

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
)

func TestGetAnimesByTitle(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/app/search/releases":
			if got := r.URL.Query().Get("query"); got != "Берсерк" {
				t.Fatalf("query = %q", got)
			}
			_, _ = w.Write([]byte(`[{"id":42,"type":{"description":"ТВ"},"name":{"main":"Берсерк"},"alias":"berserk"}]`))
		case "/api/v1/anime/releases/42":
			_, _ = w.Write([]byte(`{"id":42,"type":{"description":"ТВ"},"name":{"main":"Берсерк"},"alias":"berserk","episodes_total":24,"episodes":[{"ordinal":7,"hls_480":"https://cdn/480.m3u8","hls_720":"https://cdn/720.m3u8","hls_1080":null}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewAniLibriaClient(server.URL + "/api/v1")
	animes, err := client.GetAnimesByTitle("  Берсерк  ")
	if err != nil {
		t.Fatal(err)
	}
	if len(animes) != 1 {
		t.Fatalf("got %d anime", len(animes))
	}
	anime := animes[0]
	if anime.Provider != ProviderName || anime.Title != "Берсерк" || anime.Uname != "berserk" || anime.MediaType != "тв" {
		t.Fatalf("unexpected anime: %#v", anime)
	}
	if anime.EpCtx.AiredEpCount != 1 || anime.EpCtx.TotalEpCount != 24 {
		t.Fatalf("unexpected episode counts: %#v", anime.EpCtx)
	}
	ep := anime.EpCtx.Eps[1]
	if ep.Id != 7000 {
		t.Fatalf("episode ordinal = %d", ep.Id)
	}
	if got := ep.EmbedLinks[dubName][common.DirectPlayer720]; got != "https://cdn/720.m3u8" {
		t.Fatalf("direct link = %q", got)
	}
}

func TestSetEmbedLinksReloadsSavedEpisode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"id":1,"type":{"description":"Фильм"},"name":{"main":"Тест"},"alias":"test","episodes":[{"ordinal":1,"hls_1080":"https://cdn/1080.m3u8"}]}`))
	}))
	defer server.Close()

	client := NewAniLibriaClient(server.URL)
	anime := models.Anime{
		Id:       1,
		Provider: ProviderName,
		EpCtx: models.EpisodesContext{
			Eps: map[int]models.Episode{1: {Id: 1}},
		},
	}
	ep := anime.EpCtx.Eps[1]
	if err := client.SetEmbedLinks(&anime, &ep); err != nil {
		t.Fatal(err)
	}
	if got := ep.EmbedLinks[dubName][common.DirectPlayer1080]; got != "https://cdn/1080.m3u8" {
		t.Fatalf("direct link = %q", got)
	}
}
