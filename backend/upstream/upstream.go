package upstream

import (
	"backend/c_error"
	"backend/models"
	"backend/repo"
	"context"
	"errors"
	"fmt"
)





func GetUpstream(ctx context.Context, name string) (*models.Upstream, error) {
    // 1. Try Redis first
    upstream, err := repo.GLOBAL_RDB.GetUpstreamByName(ctx, name)

    if err == nil {
        return upstream, nil
    }

    // 2. Only query PostgreSQL if the Redis key doesn't exist
    if !errors.Is(err, c_error.ErrRedisKeyNotFound) {
        return nil, fmt.Errorf("failed to get upstream from redis: %w", err)
    }

    // 3. Fetch from PostgreSQL
    upstream, err = repo.GLOBAL_DB.UpstreamRepo.GetUpstreamByName(ctx, name)
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream from database: %w", err)
    }

    // 4. Save the upstream in Redis
    if err := repo.GLOBAL_RDB.SetUpstreamByName(ctx, upstream); err != nil {
        return nil, fmt.Errorf("failed to cache upstream in redis: %w", err)
    }

    // 5. Return upstream
    return upstream, nil
}