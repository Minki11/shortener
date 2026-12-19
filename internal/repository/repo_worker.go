package repository

import (
	"shortener/internal/models"
)

func (u *LinkRepo) RecordClick(ev models.ClickEvent) error {
	tx, err := u.db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	query1 := `UPDATE links SET clicks = clicks + 1 WHERE id = $1`
	_, err = tx.Exec(query1, ev.LinkID)
	if err != nil {
		return err
	}

	query2 := `
		INSERT INTO link_stats (link_id, stat_date, clicks)
		VALUES ($1, $2, 1)
		ON CONFLICT (link_id, stat_date)
		DO UPDATE SET clicks = link_stats.clicks + 1`
	_, err = tx.Exec(query2, ev.LinkID, ev.Date)
	if err != nil {
		return err
	}

	query3 := `
		INSERT INTO link_sources (link_id, source, clicks)
		VALUES ($1, $2, 1)
		ON CONFLICT (link_id, source)
		DO UPDATE SET clicks = link_sources.clicks + 1`
	_, err = tx.Exec(query3, ev.LinkID, ev.Source)
	if err != nil {
		return err
	}

	return tx.Commit()
}
