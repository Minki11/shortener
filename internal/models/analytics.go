package models

type DailyStat struct {
	Date   string `json:"date"`
	Clicks int    `json:"clicks"`
}

type SourceStat struct {
	Source string `json:"source"`
	Clicks int    `json:"clicks"`
}

type TopLink struct {
	Place       int    `json:"place"`
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
	TotalClicks int    `json:"total_clicks"`
}
