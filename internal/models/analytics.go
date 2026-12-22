package models

type DailyStat struct {
	Date   string `json:"date" example:"2026-12-18"`
	Clicks int    `json:"clicks" example:"10"`
}

type SourceStat struct {
	Source string `json:"source" example:"google.com"`
	Clicks int    `json:"clicks" example:"10"`
}

type TopLink struct {
	Place       int    `json:"place" example:"1"`
	ShortCode   string `json:"short_code" example:"H65Gcu"`
	OriginalURL string `json:"original_url" example:"https://www.google.com"`
	TotalClicks int    `json:"total_clicks" example:"10"`
}
