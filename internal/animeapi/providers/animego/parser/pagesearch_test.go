package parser

import (
	"strings"
	"testing"
)

func TestParseAnimesSupportsRelativeLinks(t *testing.T) {
	html := `<a title="Фрирен" href="/anime/frieren-2430">Фрирен</a>`
	animes, err := ParseAnimes(strings.NewReader(html), "https://animego.me/")
	if err != nil {
		t.Fatal(err)
	}
	if len(animes) != 1 {
		t.Fatalf("got %d animes, want 1", len(animes))
	}
	if animes[0].Id != 2430 || animes[0].Uname != "frieren-2430" {
		t.Fatalf("unexpected anime: %#v", animes[0])
	}
}

func TestParseAnimesRejectsUnrelatedLinks(t *testing.T) {
	html := `<a title="Random" href="/anime/random">Random</a>`
	animes, err := ParseAnimes(strings.NewReader(html), "https://animego.me/")
	if err != nil {
		t.Fatal(err)
	}
	if len(animes) != 0 {
		t.Fatalf("got %d animes, want 0", len(animes))
	}
}
