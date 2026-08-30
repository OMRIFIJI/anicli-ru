package direct

import (
	"net/url"
	"regexp"
	"strconv"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
)

const Origin = common.Direct

var qualityPathPattern = regexp.MustCompile(`(?i)(?:^|[/_-])(\d{3,4})(?:p)?(?:[/_.-]|$)`)

type Direct struct{}

func NewDirect() *Direct {
	return &Direct{}
}

func (d *Direct) GetVideos(link string) (map[int]common.DecodedEmbed, error) {
	quality := qualityFromURL(link)
	return map[int]common.DecodedEmbed{
		quality: {
			Video:  models.Video{Link: link},
			Origin: Origin,
		},
	}, nil
}

func qualityFromURL(link string) int {
	u, err := url.Parse(link)
	if err != nil {
		return 720
	}
	match := qualityPathPattern.FindStringSubmatch(u.Path)
	if match == nil {
		return 720
	}
	quality, err := strconv.Atoi(match[1])
	if err != nil {
		return 720
	}
	return quality
}
