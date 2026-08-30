package parser

type Release struct {
	ID            int       `json:"id"`
	Type          ValueName `json:"type"`
	Name          Name      `json:"name"`
	Alias         string    `json:"alias"`
	EpisodesTotal *int      `json:"episodes_total"`
	Episodes      []Episode `json:"episodes"`
}

type ValueName struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

type Name struct {
	Main    string `json:"main"`
	English string `json:"english"`
}

type Episode struct {
	Ordinal float64 `json:"ordinal"`
	HLS480  string  `json:"hls_480"`
	HLS720  string  `json:"hls_720"`
	HLS1080 string  `json:"hls_1080"`
}
