package repository

import (
	"database/sql"
	"url-shortener/config"
	"url-shortener/models"
)

func SaveURL(url models.ShortURL) (int64, error) {
	query := `INSERT INTO short_urls 
		(original_url, short_code, title, expires_at, active) 
		VALUES (?, ?, ?, ?, ?)`

	result, err := config.DB.Exec(query,
		url.OriginalURL,
		url.ShortCode,
		url.Title,
		url.ExpiresAt,
		url.Active,
	)
	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	return id, nil
}
func GetByShortCode(code string) (*models.ShortURL, error) {
	query := `SELECT id, original_url, short_code, title, created_at, expires_at, active 
		FROM short_urls WHERE short_code = ?`

	row := config.DB.QueryRow(query, code)

	var url models.ShortURL
	err := row.Scan(
		&url.ID,
		&url.OriginalURL,
		&url.ShortCode,
		&url.Title,
		&url.CreatedAt,
		&url.ExpiresAt,
		&url.Active,
	)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func GetByID(id int64) (*models.ShortURL, error) {
	query := `SELECT id, original_url, short_code, title, created_at, expires_at, active 
		FROM short_urls WHERE id = ?`

	row := config.DB.QueryRow(query, id)

	var url models.ShortURL
	err := row.Scan(
		&url.ID,
		&url.OriginalURL,
		&url.ShortCode,
		&url.Title,
		&url.CreatedAt,
		&url.ExpiresAt,
		&url.Active,
	)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func GetAllURLs(page, size int, search string) ([]models.ShortURL, int, error) {
	offset := (page - 1) * size

	countQuery := "SELECT COUNT(*) FROM short_urls"
	var total int

	if search != "" {
		countQuery += " WHERE original_url LIKE '%" + search + "%'"
	}
	config.DB.QueryRow(countQuery).Scan(&total)

	query := `SELECT id, original_url, short_code, title, created_at, expires_at, active 
		FROM short_urls`
	if search != "" {
		query += " WHERE original_url LIKE '%" + search + "%'"
	}
	query += " ORDER BY created_at DESC LIMIT ? OFFSET ?"

	rows, err := config.DB.Query(query, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var urls []models.ShortURL
	for rows.Next() {
		var url models.ShortURL
		rows.Scan(
			&url.ID,
			&url.OriginalURL,
			&url.ShortCode,
			&url.Title,
			&url.CreatedAt,
			&url.ExpiresAt,
			&url.Active,
		)
		urls = append(urls, url)
	}
	return urls, total, nil
}

func DeleteURL(id int64, active bool) error {
	_, err := config.DB.Exec("UPDATE short_urls SET active = 0 WHERE id = ?", id)
	return err
}

func TrackHits(code, userAgent, ip string) error {
	var shortURLID int64
	err := config.DB.QueryRow(
		"SELECT id FROM short_urls WHERE short_code = ?",
		code,
	).Scan(&shortURLID)
	if err != nil {
		return err
	}

	res, err := config.DB.Exec(
		"INSERT INTO url_clicks (short_url_id, user_agent, ip_address) VALUES (?, ?, ?)",
		shortURLID, userAgent, ip,
	)
	if err != nil {
		return err
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		return err
	}

	_, err = config.DB.Exec(
		"UPDATE short_urls SET total_clicks = total_clicks + 1 WHERE id = ?",
		shortURLID,
	)
	if err != nil {
		return err
	}

	var newTotal int64
	err = config.DB.QueryRow(
		"SELECT total_clicks FROM short_urls WHERE id = ?",
		shortURLID,
	).Scan(&newTotal)
	if err != nil {
		return err
	}

	_, err = config.DB.Exec(
		"UPDATE url_clicks SET total_clicks = ? WHERE id = ?",
		newTotal, lastID,
	)
	return err
}

func UpdateURL(id int64, req models.UpdateURLRequest) error {
	query := "UPDATE short_urls SET"
	args := []interface{}{}
	first := true

	if req.URL != "" {
		query += " original_url = ?"
		args = append(args, req.URL)
		first = false
	}

	if req.Title != "" {
		if !first {
			query += ","
		}
		query += " title = ?"
		args = append(args, req.Title)
		first = false
	}

	if req.ExpiresAt != "" {
		if !first {
			query += ","
		}
		query += " expires_at = ?"
		args = append(args, req.ExpiresAt)
	}

	query += " WHERE id = ?"
	args = append(args, id)

	_, err := config.DB.Exec(query, args...)
	return err
}

func GetByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, role 
              FROM users 
              WHERE email = ? 
              LIMIT 1`

	row := config.DB.QueryRow(query, email)

	var user models.User
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	return &user, nil
}

func CreateUser(user *models.User) error {
	query := `INSERT INTO users (email, password_hash, role)
              VALUES (?, ?, ?)`

	_, err := config.DB.Exec(query, user.Email, user.PasswordHash, user.Role)
	return err
}
