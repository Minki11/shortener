package cache

import (
	"context"
	"encoding/json"
	"shortener/internal/models"
	"time"

	"github.com/redis/go-redis/v9"
)

type LinkCache struct {
	rdb *redis.Client
}

func NewLinkCache(rdb *redis.Client) *LinkCache {
	return &LinkCache{rdb: rdb}
}

func (c *LinkCache) Set(ctx context.Context, link models.Link) error {
	data, err := json.Marshal(link)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, "link:"+link.ShortCode, data, time.Hour).Err()
}

func (c *LinkCache) Get(ctx context.Context, code string) (models.Link, error) {
	data, err := c.rdb.Get(ctx, "link:"+code).Bytes()
	if err != nil {
		return models.Link{}, err //redis.nil
	}

	var link models.Link
	if err := json.Unmarshal(data, &link); err != nil {
		return models.Link{}, err
	}

	return link, nil
}
