package animefmt

import (
	"reflect"
	"testing"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
)

func TestEpisodeEntriesUsesProviderNumbers(t *testing.T) {
	ctx := models.EpisodesContext{
		AiredEpCount: 2,
		Eps: map[int]models.Episode{
			1: {Number: "370"},
			2: {Number: "370.5"},
		},
	}
	want := []string{"370", "370.5"}
	if got := EpisodeEntries(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("EpisodeEntries() = %#v, want %#v", got, want)
	}
}
