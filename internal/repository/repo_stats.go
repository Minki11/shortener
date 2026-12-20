package repository

import (
	"shortener/internal/models"
	"time"
)

func (u *LinkRepo) GetDailyStats(linkID int, from, to time.Time) ([]models.DailyStat, error) {
	query := `
		SELECT stat_date, clicks
		FROM link_stats
		WHERE link_id = $1 and stat_date BETWEEN $2 AND $3
		ORDER BY stat_date`

	rows, err := u.db.Query(query, linkID, from, to)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	list := make([]models.DailyStat, 0)
	for rows.Next() {
		var date time.Time
		var clicks int
		err := rows.Scan(&date, &clicks)
		if err != nil {
			return nil, err
		}
		//эталон дата 2006-01-02 15:04:05
		statDate := models.DailyStat{
			Date:   date.Format("2006-01-02"),
			Clicks: clicks,
		}
		list = append(list, statDate)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return list, nil
}

func (u *LinkRepo) GetSources(linkID, limit int) ([]models.SourceStat, error) {
	query := `
		SELECT source, clicks
		FROM link_sources
		WHERE link_id = $1
		ORDER BY clicks DESC
		LIMIT $2`

	rows, err := u.db.Query(query, linkID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	list := make([]models.SourceStat, 0)
	for rows.Next() {
		var sourceStat models.SourceStat
		err := rows.Scan(&sourceStat.Source, &sourceStat.Clicks)
		if err != nil {
			return nil, err
		}
		list = append(list, sourceStat)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return list, nil
}

func (u *LinkRepo) GetTopLinks(userID, limit int) ([]models.TopLink, error) {
	query := `
		SELECT 
			DENSE_RANK() OVER (ORDER BY clicks DESC) AS rank,
			short_code,
    		original_url,
    		clicks AS total_clicks
		FROM links
		WHERE user_id = $1
		ORDER BY clicks DESC
		LIMIT $2`

	rows, err := u.db.Query(query, userID, limit)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	list := make([]models.TopLink, 0)
	for rows.Next() {
		var top models.TopLink
		err := rows.Scan(&top.Place, &top.ShortCode, &top.OriginalURL, &top.TotalClicks)
		if err != nil {
			return nil, err
		}
		list = append(list, top)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return list, nil
}
