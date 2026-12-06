package redis

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const indexPrefix = "movies:index:"
const activeIndexKey = indexPrefix + "active"
const cachePrefix = "movies:cache:"

type MovieIndex struct {
	client *redis.Client
}

func NewMovieIndex(client *redis.Client) *MovieIndex {
	return &MovieIndex{client: client}
}

func (i *MovieIndex) AddMovie(ctx context.Context, version string, id int, words []string) error {
	if len(words) == 0 {
		return nil
	}

	_, err := i.client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		for _, word := range words {
			key := indexPrefix + version + ":" + word
			pipe.SAdd(ctx, key, id)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("index movie %d: %w", id, err)
	}
	return nil
}

func (i *MovieIndex) ActiveVersion(ctx context.Context) (string, error) {
	version, err := i.client.Get(ctx, activeIndexKey).Result()
	if errors.Is(err, redis.Nil) {
		return "", fmt.Errorf("movie index is not ready")
	}
	if err != nil {
		return "", fmt.Errorf("get active movie index: %w", err)
	}
	if version == "" {
		return "", fmt.Errorf("active movie index version is empty")
	}
	return version, nil
}

func (i *MovieIndex) PublishVersion(ctx context.Context, version string) error {
	if version == "" {
		return fmt.Errorf("movie index version is empty")
	}
	if err := i.client.Set(ctx, activeIndexKey, version, 0).Err(); err != nil {
		return fmt.Errorf("publish movie index: %w", err)
	}
	return nil
}

func (i *MovieIndex) FindIDs(ctx context.Context, version string, words []string) ([]int, error) {
	if len(words) == 0 {
		return []int{}, nil
	}
	keys := make([]string, 0, len(words))
	for _, word := range words {
		keys = append(keys, indexPrefix+version+":"+word)
	}
	members, err := i.client.SInter(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("find movie IDs: %w", err)
	}
	ids := make([]int, 0, len(members))
	for _, member := range members {
		id, err := strconv.Atoi(member)
		if err != nil {
			return nil, fmt.Errorf("parse indexed movie ID %q: %w", member, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}
