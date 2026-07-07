package models

import "time"

type Click struct {
	ID         int64     `json:"id"`
	ShortURLID int64     `json:"shortUrlId"`
	ClickedAt  time.Time `json:"clickedAt"`
	UserAgent  string    `json:"userAgent"`
	IPAddress  string    `json:"ip"`
}

type MonthlyClick struct {
	Month       string `json:"month"`
	TotalClicks int    `json:"totalClicks"`
}

type DailyClick struct {
	Date   string `json:"date"`
	Clicks int    `json:"totalClicks"`
}

type MonthlyResponse struct {
	ShortCode   string         `json:"shortCode"`
	MonthlyData []MonthlyClick `json:"monthlyData"`
}

type DailyResponse struct {
	ShortCode string       `json:"shortCode"`
	Month     string       `json:"month"`
	DailyData []DailyClick `json:"dailyData"`
}

type AnalyticsSummary struct {
	ShortCode   string `json:"shortCode"`
	TotalClicks int    `json:"totalClicks"`
}

type URLAnalytics struct {
	ShortCode   string `json:"shortCode"`
	TotalClicks int    `json:"totalClicks"`
}
