package player

import (
	"testing"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
)

func TestConverterAcceptsCurrentKodikDomain(t *testing.T) {
	converter, err := NewPlayerLinkConverter([]string{common.KodikDomain})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := converter.Handlers[common.Kodik]; !ok {
		t.Fatal("Kodik handler is not enabled")
	}
}

func TestConverterSupportsDirectLinksWithoutConfig(t *testing.T) {
	converter, err := NewPlayerLinkConverter([]string{common.KodikDomain})
	if err != nil {
		t.Fatal(err)
	}
	links := models.EmbedLinks{
		"AniLibria": {
			common.DirectPlayer720: "https://cdn.example/videos/720/file.m3u8",
		},
	}
	videos, err := converter.Convert(links)
	if err != nil {
		t.Fatal(err)
	}
	if got := videos["AniLibria"][720].Link; got != "https://cdn.example/videos/720/file.m3u8" {
		t.Fatalf("direct link = %q", got)
	}
}
