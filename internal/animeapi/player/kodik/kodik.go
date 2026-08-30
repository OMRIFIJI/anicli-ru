package kodik

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/models"
	"github.com/OMRIFIJI/anicli-ru/internal/animeapi/player/common"
	httpkit "github.com/OMRIFIJI/anicli-ru/internal/httpkit"
	"github.com/OMRIFIJI/anicli-ru/internal/logger"
)

const (
	Origin      = common.Kodik
	caesarShift = 18
)

type Kodik struct {
	client     *httpkit.HttpClient
	postClient http.Client
}

func NewKodik() *Kodik {
	client := httpkit.NewHttpClient(
		map[string]string{
			"Referer":         common.DefaultReferer,
			"Accept-Language": "ru-RU",
		},
		httpkit.WithRetries(2),
	)

	tr := &http.Transport{
		MaxIdleConns:       70,
		DisableCompression: true,
	}
	postClient := http.Client{
		Transport: tr,
		Timeout:   5 * time.Second,
	}

	k := Kodik{
		client:     client,
		postClient: postClient,
	}

	return &k
}

func (k *Kodik) GetVideos(embedLink string) (map[int]common.DecodedEmbed, error) {
	embedLink = common.AppendHttp(embedLink)
	embedURL, err := url.Parse(embedLink)
	if err != nil || embedURL.Host == "" {
		return nil, errors.New("некорректная ссылка на плеер kodik")
	}
	baseURL := embedURL.Scheme + "://" + embedURL.Host

	res, err := k.client.Get(embedLink)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	payload, err := k.getApiPayload(resBody)
	if err != nil {
		return nil, err
	}

	clientApi := httpkit.NewHttpClient(
		map[string]string{
			"Origin":       baseURL,
			"Referer":      embedLink,
			"Accept":       "application/json, text/javascript, */*; q=0.01",
			"Content-Type": "application/x-www-form-urlencoded; charset=UTF-8",
		},
		httpkit.FromClient(&k.postClient),
	)

	resApi, err := clientApi.Post(baseURL+"/ftor", bytes.NewBuffer(payload))
	if err != nil {
		return nil, err
	}
	defer resApi.Body.Close()

	resApiBody, err := io.ReadAll(resApi.Body)
	if err != nil {
		return nil, err
	}

	var vidData videoData
	err = json.Unmarshal(resApiBody, &vidData)
	if err != nil {
		return nil, err
	}

	links := k.videoDataToLinks(vidData, embedLink)
	if len(links) == 0 {
		return nil, errors.New("не найдено ни одной ссылки")
	}

	return links, nil
}

func (k *Kodik) videoDataToLinks(vidData videoData, embedLink string) map[int]common.DecodedEmbed {
	links := make(map[int]common.DecodedEmbed)

	mpvOpts := []string{
		fmt.Sprintf(`--http-header-fields="Referer: %s","Accept-Language: ru-RU"`, embedLink),
	}

	for key, val := range vidData.Links {
		if len(val) == 0 {
			logger.ErrorLog.Println("Ошибка обработки json в Kodik.")
			continue
		}
		decodedUrl, err := decodeUrl(val[0].Src)
		if err != nil {
			logger.ErrorLog.Printf("Ошибка расшифровки %s в Kodik. %s\n", val[0].Src, err)
			continue
		}
		ind := strings.Index(decodedUrl, ":hls:manifest")

		var link string
		if ind != -1 {
			link = decodedUrl[:ind]
		} else {
			link = decodedUrl
		}

		quality, err := strconv.Atoi(key)
		if err != nil {
			logger.ErrorLog.Printf("Ошибка обработки качества видео в Kodik. %s\n", err)
			continue
		}

		video := models.Video{
			Link:    link,
			MpvOpts: mpvOpts,
		}
		links[quality] = common.DecodedEmbed{
			Video:  video,
			Origin: Origin,
		}
	}

	return links
}

func (k *Kodik) getApiPayload(resBody []byte) ([]byte, error) {
	body := string(resBody)
	payload := make(url.Values)
	for _, key := range []string{"domain", "d_sign", "pd", "pd_sign", "ref", "ref_sign"} {
		re := regexp.MustCompile(`var\s+` + regexp.QuoteMeta(key) + `\s*=\s*["']([^"']*)["']\s*;`)
		match := re.FindStringSubmatch(body)
		if match == nil {
			return nil, errors.New("ответ от kodik не удалось обработать")
		}
		payloadKey := key
		if key == "domain" {
			payloadKey = "d"
		}
		payload.Set(payloadKey, match[1])
	}

	re := regexp.MustCompile(`(?:videoInfo|vInfo)\.type\s*=\s*['"](.+?)['"]\s*;\s*(?:videoInfo|vInfo)\.hash\s*=\s*['"](.+?)['"]\s*;\s*(?:videoInfo|vInfo)\.id\s*=\s*['"](.+?)['"]`)
	match := re.FindStringSubmatch(body)
	if match == nil {
		return nil, errors.New("ответ от kodik не удалось обработать")
	}
	payload.Set("type", match[1])
	payload.Set("hash", match[2])
	payload.Set("id", match[3])

	return []byte(payload.Encode()), nil
}

// Шифр Цезаря со сдвигом
func decodeCaesar(input string) string {
	var result strings.Builder
	for _, char := range input {
		switch {
		case 'a' <= char && char <= 'z':
			result.WriteRune((char-'a'+caesarShift)%26 + 'a')
		case 'A' <= char && char <= 'Z':
			result.WriteRune((char-'A'+caesarShift)%26 + 'A')
		default:
			result.WriteRune(char)
		}
	}
	return result.String()
}

func padBase64(base64Str string) string {
	padLength := len(base64Str) % 4
	if padLength != 0 {
		base64Str += strings.Repeat("=", 4-padLength)
	}
	return base64Str
}

func decodeUrl(urlEncoded string) (string, error) {
	if isDecoded(urlEncoded) {
		return common.AppendHttp(urlEncoded), nil
	}

	base64URL := decodeCaesar(urlEncoded)

	base64URL = padBase64(base64URL)
	decodedBytes, err := base64.StdEncoding.DecodeString(base64URL)
	if err != nil {
		return "", err
	}
	decodedURL := string(decodedBytes)

	decodedURL = common.AppendHttp(decodedURL)

	return decodedURL, nil
}

func isDecoded(url string) bool {
	return strings.Contains(url, "cloud.kodik")
}
