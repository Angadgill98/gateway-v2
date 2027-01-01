package repo

import (
	"context"
	"encoding/json"
	"engine/engine/c_error"
	"engine/models"
	"fmt"

	"github.com/redis/go-redis/v9"
)


type RDB struct {
    Pool *redis.Client
}

func NewRDB(addr string, password string, db int) *RDB {
    pool := redis.NewClient(&redis.Options{
        Addr:     addr,
        Password: password,
        DB:       db,
    })

    return &RDB{
        Pool: pool,
    }
}

var redis_key="gateway:"

var (
    GLOBAL_RDB *RDB
    redisKey  = "gateway:"
)

func InitRedis(addr string, password string, db int) {
    GLOBAL_RDB = NewRDB(addr, password, db)
}


func (rdb *RDB) SetUpstream(ctx context.Context, upstream *models.Upstream) error {
    key := fmt.Sprintf("%supstream:%s", redisKey, upstream.ID)

    routeIDs, err := json.Marshal(upstream.RouteIDs)
    if err != nil {
        return fmt.Errorf("failed to marshal route IDs: %w", err)
    }
    
    destinationIDs, err := json.Marshal(upstream.DestinationIDs)
    if err != nil {
        return fmt.Errorf("failed to marshal destination IDs: %w", err)
    }

    data := map[string]interface{}{
        "id":              upstream.ID,
        "name":            upstream.Name,
        "route_ids":       routeIDs,
        "destination_ids": destinationIDs,
        "load_balancing":  upstream.LoadBalancing.Algorithm,
    }

    return rdb.Pool.HSet(ctx, key, data).Err()
}

func (rdb *RDB) GetUpstream(ctx context.Context, upstreamID string) (map[string]string, error) {
    key := fmt.Sprintf("%supstream:%s", redisKey, upstreamID)

    data, err := rdb.Pool.HGetAll(ctx, key).Result()
    if err != nil {
        return nil, err
    }

    if len(data) == 0 {
        return nil, c_error.ErrRedisKeyNotFound
    }

    return data, nil
}


func (rdb *RDB) SetRoute(ctx context.Context, route *models.Route) error {
    key := fmt.Sprintf("%sroute:%s", redisKey, route.RouteID)

    methods, err := json.Marshal(route.Methods)
    if err != nil {
        return fmt.Errorf("failed to marshal route methods: %w", err)
    }

    opts, err := json.Marshal(route.Opts)
    if err != nil {
        return fmt.Errorf("failed to marshal route options: %w", err)
    }

    data := map[string]interface{}{
        "route_id":    route.RouteID,
        "upstream_id": route.UpstreamID,
        "route_name":  route.RouteName,
        "path":        route.Path,
        "methods":     methods,
        "opts":        opts,
    }

    return rdb.Pool.HSet(ctx, key, data).Err()
}

func (rdb *RDB) GetRoute(ctx context.Context, routeID string) (map[string]string, error) {
    key := fmt.Sprintf("%sroute:%s", redisKey, routeID)

    data, err := rdb.Pool.HGetAll(ctx, key).Result()
    if err != nil {
        return nil, err
    }

    if len(data) == 0 {
        return nil, c_error.ErrRedisKeyNotFound
    }

    return data, nil
}


func (rdb *RDB) SetDestination(ctx context.Context, destination *models.UpstreamInstance) error {
    key := fmt.Sprintf("%sdestination:%s", redisKey, destination.ID)

    data := map[string]interface{}{
        "id":                    destination.ID,
        "upstream_id":           destination.UpstreamID,
        "url":                   destination.URL,
        "weight":                destination.Weight,
        "healthy":               destination.Healthy,
        "active":                destination.Active,
        "health_check_route":    destination.HealthCheckRoute,
        "health_check_interval": destination.HealthCheckInterval,
    }

    return rdb.Pool.HSet(ctx, key, data).Err()
}

func (rdb *RDB) GetDestination(ctx context.Context, destinationID string) (map[string]string, error) {
    key := fmt.Sprintf("%sdestination:%s", redisKey, destinationID)

    data, err := rdb.Pool.HGetAll(ctx, key).Result()
    if err != nil {
        return nil, err
    }

    if len(data) == 0 {
        return nil, c_error.ErrRedisKeyNotFound
    }

    return data, nil
}