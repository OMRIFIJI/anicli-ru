package parser

import (
	"io"
	"net/url"
	"strconv"
	"strings"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"

	"golang.org/x/net/html"
)

func parseAnime(n *html.Node, searchPos int, baseURL *url.URL) *models.Anime {
	var href, title string
	for _, attr := range n.Attr {
		if attr.Key == "href" {
			href = attr.Val
		}
		if attr.Key == "title" {
			title = attr.Val
		}
	}
	if href == "" || title == "" {
		return nil
	}
	hrefURL, err := url.Parse(href)
	if err != nil {
		return nil
	}
	if hrefURL.IsAbs() && !strings.EqualFold(hrefURL.Hostname(), baseURL.Hostname()) {
		return nil
	}
	if !strings.HasPrefix(hrefURL.Path, "/anime/") {
		return nil
	}
	href = hrefURL.Path

	idInd := strings.LastIndex(href, "-") + 1
	if idInd <= 0 || idInd >= len(href) {
		return nil
	}

	unameInd := strings.LastIndex(href, "/") + 1
	if len(title) > 0 {
		id, err := strconv.Atoi(href[idInd:])
		if err != nil {
			return nil
		}
		uname := href[unameInd:]
		return &models.Anime{
			Id:        id,
			Uname:     uname,
			Title:     title,
			Provider:  "animego",
			SearchPos: searchPos,
		}
	} else {
		return nil
	}
}

func ParseAnimes(r io.Reader, urlBase string) ([]*models.Anime, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return nil, err
	}

	baseURL, err := url.Parse(urlBase)
	if err != nil {
		return nil, err
	}
	var animeSlice []*models.Anime
	searchPos := 0
	for n := range doc.Descendants() {
		if n.Type == html.ElementNode && n.Data == "a" {
			anime := parseAnime(n, searchPos, baseURL)
			if anime != nil {
				animeSlice = append(animeSlice, anime)
				searchPos++
			}
		}
	}

	return animeSlice, nil
}
