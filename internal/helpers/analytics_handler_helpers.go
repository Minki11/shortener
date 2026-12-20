package helpers

import (
	"errors"
	"net/http"
	"strconv"
)

func ParseLimit(r *http.Request, def, max int) (int, error) {
	limit := def

	q := r.URL.Query().Get("limit")
	if q != "" {
		var err error
		limit, err = strconv.Atoi(q)
		if err != nil {
			return 0, errors.New("invalid limit")
		}
	}

	if limit <= 0 {
		return 0, errors.New("error limit must be > 0")
	}
	if limit > max {
		limit = max
	}
	return limit, nil
}
