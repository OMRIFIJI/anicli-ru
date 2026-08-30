package parser

import (
	"strings"
	"testing"
)

func TestParseCurrentEpisodeIDs(t *testing.T) {
	body := `{"data":{"content":"<div data-episode-number=\"1\" data-episode-page=\"0\" data-episode=\"31683\"></div>","page":0,"pageSize":100,"total":500}}`
	ids, pages, err := ParseEpPage(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if ids[1] != 31683 {
		t.Fatalf("episode id = %d, want 31683", ids[1])
	}
	if pages != 5 {
		t.Fatalf("page count = %d, want 5", pages)
	}
}

func TestParseCurrentEmbedLinks(t *testing.T) {
	body := `{"data":{"content":"<button data-translation=\"81\"><span class=\"text-truncate\">Dream Cast</span></button><button data-player=\"//kodikplayer.com/seria/1/hash/720p?x=1&amp;y=2\" data-provider=\"19\" data-ptranslation=\"81\"></button>"}}`
	links, err := ParseEmbedLinks(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if got := links["Dream Cast"]["kodikplayer.com"]; got != "//kodikplayer.com/seria/1/hash/720p?x=1&y=2" {
		t.Fatalf("kodik link = %q", got)
	}
}

func TestParseCurrentMediaStatus(t *testing.T) {
	body := `<div>Тип</div><div class="value">Сериал</div><div>Эпизоды</div><div class="value">28</div>`
	aired, total, mediaType, err := ParseMediaStatus(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if aired != 28 || total != 28 || mediaType != "сериал" {
		t.Fatalf("got aired=%d total=%d type=%q", aired, total, mediaType)
	}
}
