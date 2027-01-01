package route

// import (
// 	"backend/c_error"
// 	"backend/models"
// 	"backend/repo"
// 	"context"
// 	"errors"
// 	"fmt"
// )







// func GetRoute(ctx context.Context, upstreamName string, upstreamID string, path string) (*models.Route, error) {
//     // 1. Try Redis first
//     route, err := repo.GLOBAL_RDB.GetRouteByPath(ctx, upstreamName, path)

//     if err == nil {
//         return route, nil
//     }

//     // 2. Only fall back to PostgreSQL on a cache miss
//     if !errors.Is(err, c_error.ErrRedisKeyNotFound) {
//         return nil, fmt.Errorf("failed to get route from redis: %w", err)
//     }

//     // 3. Fetch from PostgreSQL
//     route, err = repo.GLOBAL_DB.RouteRepo.GetRouteByPath(ctx, upstreamID, path)
//     if err != nil {
//         return nil, fmt.Errorf("failed to get route from database: %w", err)
//     }

//     // 4. Cache the route in Redis
//     if err := repo.GLOBAL_RDB.SetRouteByPath(ctx, upstreamName, route); err != nil {
//         return nil, fmt.Errorf("failed to cache route in redis: %w", err)
//     }

//     // 5. Return route
//     return route, nil
// }