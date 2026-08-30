package anilibria

import (
	"net/url"
	"path"
	"strconv"
	"strings"
)

type urlBuilder struct {
	base *url.URL
}

func newURLBuilder(fullDomain string) urlBuilder {
	if !strings.Contains(fullDomain, "://") {
		fullDomain = "https://" + fullDomain
	}
	base, _ := url.Parse(fullDomain)
	return urlBuilder{base: base}
}

func (b urlBuilder) searchByTitle(title string) string {
	u := *b.base
	u.Path = path.Join(u.Path, "app/search/releases")
	query := u.Query()
	query.Set("query", title)
	u.RawQuery = query.Encode()
	return u.String()
}

func (b urlBuilder) releaseByID(id int) string {
	u := *b.base
	u.Path = path.Join(u.Path, "anime/releases", strconv.Itoa(id))
	return u.String()
}
