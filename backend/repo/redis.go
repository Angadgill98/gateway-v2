package repo

// import (
// 	"backend/c_error"
// 	"backend/models"
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"strings"

// 	"github.com/redis/go-redis/v9"
// )



// type RDB struct {
//     Pool *redis.Client
// }

// func NewRDB(addr string, password string, db int) *RDB {
//     pool := redis.NewClient(&redis.Options{
//         Addr:     addr,
//         Password: password,
//         DB:       db,
//     })

//     return &RDB{
//         Pool: pool,
//     }
// }

// var redis_key="gateway:"

// var (
//     GLOBAL_RDB *RDB
//     redisKey  = "gateway:"
// )

// func InitRedis(addr string, password string, db int) {
//     GLOBAL_RDB = NewRDB(addr, password, db)
// }

// // func (rdb *RDB) GetUpstreamByID(ctx context.Context, id string) (*models.Upstream, error) {
// //     key := fmt.Sprintf("%s:upstream:id:%s", redisKey, id)

// //     data, err := rdb.Pool.Get(ctx, key).Result()
// //     if err != nil {
// //         return nil, fmt.Errorf("failed to get upstream by ID: %w", err)
// //     }

// //     upstream := &models.Upstream{}

// //     if err := json.Unmarshal([]byte(data), upstream); err != nil {
// //         return nil, fmt.Errorf("failed to decode upstream: %w", err)
// //     }

// //     return upstream, nil
// // }


// func (rdb *RDB) SetUpstreamByName(ctx context.Context, upstream *models.Upstream) error {
//     key := fmt.Sprintf("%s:upstream:%s", redisKey, upstream.Name)

//     destinationsJSON, err := json.Marshal(upstream.Destinations)
//     if err != nil {
//         return fmt.Errorf("failed to marshal upstream destinations: %w", err)
//     }

//     err = rdb.Pool.HSet(ctx, key, map[string]interface{}{
//         "id":           upstream.ID,
//         "name":         upstream.Name,
//         "destinations": destinationsJSON,
//     }).Err()

//     if err != nil {
//         return fmt.Errorf("failed to set upstream: %w", err)
//     }

//     return nil
// }

// func (rdb *RDB) GetUpstreamByName(ctx context.Context, name string) (*models.Upstream, error) {
//     key := fmt.Sprintf("%s:upstream:%s", redisKey, name)

//     data, err := rdb.Pool.HGetAll(ctx, key).Result()
//     if err != nil {
//         return nil, fmt.Errorf("failed to get upstream: %w", err)
//     }

//     if len(data) == 0 {
//         return nil, c_error.ErrRedisKeyNotFound
//     }

//     upstream := &models.Upstream{
//         ID:      data["id"],
//         Name:    data["name"],
//         RouteIDs: []string{},
//     }

//     if err := json.Unmarshal([]byte(data["destinations"]), &upstream.Destinations); err != nil {
//         return nil, fmt.Errorf("failed to unmarshal upstream destinations: %w", err)
//     }

//     return upstream, nil
// }



// func (rdb *RDB) SetRouteByPath(ctx context.Context, upstreamName string, route *models.Route) error {
//     key := fmt.Sprintf("%s:route:upstream:%s:route:%s", redisKey, upstreamName, route.Path)

//     err := rdb.Pool.HSet(ctx, key, map[string]interface{}{
//         "route_id":   route.RouteID,
//         "upstream_id": route.UpstreamID,
//         "route_name": route.RouteName,
//         "path":       route.Path,
//         "methods":    strings.Join(route.Methods, ","),
//     }).Err()

//     if err != nil {
//         return fmt.Errorf("failed to set route in redis: %w", err)
//     }

//     return nil
// }

// func (rdb *RDB) GetRouteByPath(ctx context.Context, upstreamName string, path string) (*models.Route, error) {
//     key := fmt.Sprintf("%s:route:upstream:%s:route:%s", redisKey, upstreamName, path)

//     data, err := rdb.Pool.HGetAll(ctx, key).Result()
//     if err != nil {
//         return nil, fmt.Errorf("failed to get route from redis: %w", err)
//     }

//     if len(data) == 0 {
//         return nil, c_error.ErrRedisKeyNotFound
//     }

//     methods := []string{}
//     if data["methods"] != "" {
//         methods = strings.Split(data["methods"], ",")
//     }

//     return &models.Route{
//         RouteID:    data["route_id"],
//         UpstreamID: data["upstream_id"],
//         RouteName:  data["route_name"],
//         Path:       data["path"],
//         Methods:    methods,
//     }, nil
// }



// var tokenBucketScript = redis.NewScript(`
// 	local key = KEYS[1]
	
// 	local capacity = tonumber(ARGV[1])
// 	local refill_rate = tonumber(ARGV[2])
	
// 	local time = redis.call("TIME")
// 	local current_time = tonumber(time[1]) + tonumber(time[2]) / 1000000
	
// 	local bucket = redis.call("HMGET", key, "current", "last_refill")
	
// 	local current = tonumber(bucket[1])
// 	local last_refill = tonumber(bucket[2])
	
// 	if current == nil then
// 	    current = capacity
// 	    last_refill = current_time
// 	end
	
// 	local elapsed = math.max(0, current_time - last_refill)
// 	current = math.min(capacity, current + elapsed * refill_rate)
	
// 	local allowed = 0
	
// 	if current >= 1 then
// 	    current = current - 1
// 	    allowed = 1
// 	end
	
// 	redis.call("HSET", key, "current", current, "last_refill", current_time)
	
// 	return {allowed, current}
// `)

// func (rdb *RDB) CheckRouteTokenBucket(ctx context.Context, upstreamName string, path string, opts *models.RateLimitOptions) (bool, error) {
//     key := fmt.Sprintf("%s:routes_bucket:upstream:%s:route:%s", redisKey, upstreamName, path)

//     result, err := tokenBucketScript.Run(ctx, rdb.Pool, []string{key}, opts.Capacity, opts.RefillRate).Slice()
//     if err != nil {
//         return false, fmt.Errorf("failed to check route token bucket: %w", err)
//     }

//     allowed, ok := result[0].(int64)
//     if !ok {
//         return false, fmt.Errorf("unexpected token bucket response")
//     }

//     return allowed == 1, nil
// }


