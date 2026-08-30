package parser

type animeGoJson struct {
	Content string `json:"content"`
	Data    struct {
		Content  string `json:"content"`
		Page     int    `json:"page"`
		PageSize int    `json:"pageSize"`
		Total    int    `json:"total"`
	} `json:"data"`
}

func (j animeGoJson) content() string {
	if j.Data.Content != "" {
		return j.Data.Content
	}
	return j.Content
}

func (j animeGoJson) pageCount() int {
	if j.Data.PageSize <= 0 || j.Data.Total <= 0 {
		return 1
	}
	return (j.Data.Total + j.Data.PageSize - 1) / j.Data.PageSize
}
