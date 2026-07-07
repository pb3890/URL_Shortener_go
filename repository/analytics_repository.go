package repository

import (
	"url-shortener/config"
	"url-shortener/models"
)

func SaveClick(click models.Click) error {
	query := `INSERT INTO url_clicks 
		(short_url_id, clicked_at, user_agent, ip_address) 
		VALUES (?, NOW(), ?, ?)`

	_, err := config.DB.Exec(query,
		click.ShortURLID,
		click.UserAgent,
		click.IPAddress,
	)
	return err
}

func GetTotalClicks(shortURLID int64) (int, error) {
	var count int
	query := "SELECT COUNT(*) FROM url_clicks WHERE short_url_id = ?"
	err := config.DB.QueryRow(query, shortURLID).Scan(&count)
	return count, err
}

func GetMonthlyClicks(shortURLID int64) ([]models.MonthlyClick, error) {
	query := `SELECT 
		MONTHNAME(clicked_at) as month,
		COUNT(*) as total_clicks
		FROM url_clicks
		WHERE short_url_id = ?
		GROUP BY MONTHNAME(clicked_at), MONTH(clicked_at)
		ORDER BY MONTH(clicked_at) ASC`

	rows, err := config.DB.Query(query, shortURLID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var monthly []models.MonthlyClick
	for rows.Next() {
		var m models.MonthlyClick
		rows.Scan(&m.Month, &m.TotalClicks)
		monthly = append(monthly, m)
	}
	return monthly, nil
}

func GetClicksByMonth(shortURLID int64, monthName string) ([]models.DailyClick, error) {
	query := `SELECT 
		DATE(clicked_at) as date,
		COUNT(*) as clicks
		FROM url_clicks
		WHERE short_url_id = ?
		AND MONTHNAME(clicked_at) = ?
		GROUP BY DATE(clicked_at), DAYNAME(clicked_at)
		ORDER BY DATE(clicked_at) ASC`

	rows, err := config.DB.Query(query, shortURLID, monthName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var daily []models.DailyClick
	for rows.Next() {
		var d models.DailyClick
		rows.Scan(&d.Date, &d.Clicks)
		daily = append(daily, d)
	}
	return daily, nil
}

func GetRecentClicks(shortURLID int64) ([]models.Click, error) {
	query := `SELECT id, short_url_id, clicked_at, user_agent, ip_address 
		FROM url_clicks 
		WHERE short_url_id = ? 
		ORDER BY clicked_at DESC 
		LIMIT 10`

	rows, err := config.DB.Query(query, shortURLID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clicks []models.Click
	for rows.Next() {
		var c models.Click
		rows.Scan(&c.ID, &c.ShortURLID, &c.ClickedAt, &c.UserAgent, &c.IPAddress)
		clicks = append(clicks, c)
	}
	return clicks, nil
}

func GetAnalticsByTrackHits(code string) ([]models.URLAnalytics, error) {
	var stats models.URLAnalytics

	var shortURLID int64
	err := config.DB.QueryRow(
		"SELECT id, short_code FROM short_urls WHERE short_code = ?",
		code,
	).Scan(&shortURLID, &stats.ShortCode)
	if err != nil {
		return nil, err
	}

	err = config.DB.QueryRow(
		"SELECT total_clicks FROM url_clicks WHERE short_url_id = ?",
		shortURLID,
	).Scan(&stats.TotalClicks)
	if err != nil {
		return nil, err
	}
	return []models.URLAnalytics{stats}, nil
}
