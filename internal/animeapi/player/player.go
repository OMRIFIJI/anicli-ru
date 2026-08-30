package player

import (
	"errors"
	"fmt"
	"sync"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/aksor"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/alloha"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/aniboom"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/anilib"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/direct"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/kodik"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/sibnet"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/sovrom"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/vk"
	httpkit "github.com/OMRIFIJI/anicli-ru/internal/httpkit"
	"github.com/OMRIFIJI/anicli-ru/internal/logger"
)

type embedHandler interface {
	GetVideos(string) (map[int]common.DecodedEmbed, error)
}

type PlayerLinkConverter struct {
	Handlers        map[common.PlayerOrigin]embedHandler
	priorityMap     map[common.PlayerOrigin]int
	playerOriginMap map[string]common.PlayerOrigin
}

func NewPlayerLinkConverter(playerDomains []string) (*PlayerLinkConverter, error) {
	playerOriginMap := common.NewPlayerOriginMap()
	priorityMap := getPriorityMap()

	plc := PlayerLinkConverter{
		priorityMap:     priorityMap,
		playerOriginMap: playerOriginMap,
	}

	newHandlerMap := map[common.PlayerOrigin]func() embedHandler{
		common.Aniboom: func() embedHandler { return aniboom.NewAniboom() },
		common.Kodik:   func() embedHandler { return kodik.NewKodik() },
		common.Sibnet:  func() embedHandler { return sibnet.NewSibnet() },
		common.VK:      func() embedHandler { return vk.NewVK() },
		common.Alloha:  func() embedHandler { return alloha.NewAlloha() },
		common.Aksor:   func() embedHandler { return aksor.NewAksor() },
		common.Sovrom:  func() embedHandler { return sovrom.NewSovrom() },
		common.Anilib:  func() embedHandler { return anilib.NewAnilib() },
		common.Direct:  func() embedHandler { return direct.NewDirect() },
	}

	handlers := make(map[common.PlayerOrigin]embedHandler)
	// Direct links are not a network player and therefore do not belong in config.
	handlers[common.Direct] = newHandlerMap[common.Direct]()

	for _, domain := range playerDomains {
		origin, ok := plc.playerOriginMap[domain]
		if !ok {
			return nil, fmt.Errorf("обработчик плеера %s не существует", domain)
		}
		if _, exists := handlers[origin]; !exists {
			handlers[origin] = newHandlerMap[origin]()
		}
	}

	plc.Handlers = handlers

	return &plc, nil
}

func SyncedDomains() []string {
	dialer := httpkit.NewDialer()
	playerOriginMap := common.NewPlayerOriginMap()

	reachableDomains := make([]string, 0, len(common.GetPlayerDomains()))
	reachableOrigins := make(map[common.PlayerOrigin]bool)
	for _, domain := range common.GetPlayerDomains() {
		origin := playerOriginMap[domain]
		if reachableOrigins[origin] {
			continue
		}
		url := "https://" + domain
		if _, err := dialer.Dial(url); err != nil {
			logger.ErrorLog.Println(err)
			continue
		}
		reachableOrigins[origin] = true
		reachableDomains = append(reachableDomains, domain)
	}
	return reachableDomains
}

// Задаёт приоритет плееров.
// При удалении дубликатов остаются видео плеера высшего приоритета.
func getPriorityMap() map[common.PlayerOrigin]int {
	return map[common.PlayerOrigin]int{
		direct.Origin:  8, // Прямая ссылка от источника
		aniboom.Origin: 7, // Высокий приоритет
		kodik.Origin:   6,
		vk.Origin:      5,
		alloha.Origin:  4,
		aksor.Origin:   3,
		anilib.Origin:  2,
		sovrom.Origin:  1,
		sibnet.Origin:  0, // Низкий приоритет
	}
}

type decodedDub struct {
	dubName string
	links   map[int][]common.DecodedEmbed
}

func (plc *PlayerLinkConverter) Convert(embedLinks models.EmbedLinks) (models.VideoLinks, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex

	videoLinks := make(models.VideoLinks)
	for dubName, playerLinks := range embedLinks {
		wg.Add(1)
		go func(dubName string, playerLinks map[string]string) {
			defer wg.Done()

			decDub := plc.convertDub(dubName, playerLinks)
			if decDub == nil {
				return
			}

			mu.Lock()
			defer mu.Unlock()
			videoLinks[decDub.dubName] = make(map[int]models.Video)
			for quality, decodedEmbed := range decDub.links {
				videoLinks[decDub.dubName][quality] = plc.bestVideo(decodedEmbed)
			}
		}(dubName, playerLinks)
	}
	wg.Wait()

	if len(videoLinks) == 0 {
		return nil, errors.New("не удалось найти эту серию")
	}

	return videoLinks, nil
}

func (plc *PlayerLinkConverter) convertDub(dubName string, playerLinks map[string]string) *decodedDub {
	links := make(map[int][]common.DecodedEmbed)
	for playerName, link := range playerLinks {
		playerOrigin, ok := plc.playerOriginMap[playerName]
		if !ok {
			logger.WarnLog.Printf("Нет реализации обработки плеера %s %s\n", playerName, link)
			continue
		}
		handler, ok := plc.Handlers[playerOrigin]
		if !ok {
			continue
		}

		qualityToVideo, err := handler.GetVideos(link)
		if err != nil {
			logger.ErrorLog.Printf("Ошибка обработки плеера %s, %s\n", playerName, err)
			continue
		}

		for quality := range qualityToVideo {
			links[quality] = append(links[quality], qualityToVideo[quality])
		}
	}

	if len(links) == 0 {
		return nil
	}

	return &decodedDub{
		dubName: dubName,
		links:   links,
	}
}

func (plc *PlayerLinkConverter) isOriginGreater(a, b common.DecodedEmbed) bool {
	return plc.priorityMap[a.Origin] > plc.priorityMap[b.Origin]
}

func (plc *PlayerLinkConverter) bestVideo(decodedEmbed []common.DecodedEmbed) models.Video {
	bestDecode := decodedEmbed[0]

	for _, decode := range decodedEmbed {
		if plc.isOriginGreater(decode, bestDecode) {
			bestDecode = decode
		}
	}

	return bestDecode.Video
}
