package services

import (
	"url-shortener/models"
	"url-shortener/repository"
)

func TrackClick(shortURLID int64, userAgent, ipAddress string) {
	click := models.Click{
		ShortURLID: shortURLID,
		UserAgent:  userAgent,
		IPAddress:  ipAddress,
	}
	repository.SaveClick(click)
}

func GetAnalyticsSummary(shortCode string) (*models.AnalyticsSummary, error) {
	url, err := repository.GetByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	total, err := repository.GetTotalClicks(url.ID)
	if err != nil {
		return nil, err
	}

	return &models.AnalyticsSummary{
		ShortCode:   shortCode,
		TotalClicks: total,
	}, nil
}

func GetMonthlyClicks(shortCode string) ([]models.MonthlyClick, error) {
	url, err := repository.GetByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	return repository.GetMonthlyClicks(url.ID)
}

func GetClicksByMonth(shortCode string, monthName string) ([]models.DailyClick, error) {
	url, err := repository.GetByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	return repository.GetClicksByMonth(url.ID, monthName)
}

func GetRecentClicks(shortCode string) ([]models.Click, error) {
	url, err := repository.GetByShortCode(shortCode)
	if err != nil {
		return nil, err
	}
	return repository.GetRecentClicks(url.ID)
}

func GetAnalyticsByTrackHits(code string) ([]models.URLAnalytics, error) {
	if _, err := repository.GetByShortCode(code); err != nil {
		return nil, err
	}
	return repository.GetAnalticsByTrackHits(code)
}
