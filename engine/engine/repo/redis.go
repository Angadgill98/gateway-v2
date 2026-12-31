package repo

import "github.com/redis/go-redis/v9"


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