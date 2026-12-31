package repo

import (
	"context"
	"engine/models"
	"fmt"
	"os"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)



type DB struct {
    Pool         *pgxpool.Pool
    UpstreamRepo *UpstreamRepo
    RouteRepo    *RouteRepo
}

func NewDB(pool *pgxpool.Pool) *DB {
    return &DB{
        Pool:         pool,
        UpstreamRepo: NewUpstreamRepo(pool),
        RouteRepo:    NewRouteRepo(pool),
    }
}

func NewDbPool() (*pgxpool.Pool, error) {
    connString := fmt.Sprintf(
        "postgres://%s:%s@%s:%s/%s",
        os.Getenv("POSTGRES_USER"),
        os.Getenv("POSTGRES_PASSWORD"),
        os.Getenv("POSTGRES_HOST"),
        os.Getenv("POSTGRES_PORT"),
        os.Getenv("POSTGRES_DB"),
    )

    pool, err := pgxpool.New(context.Background(), connString)
    if err != nil {
        return nil, err
    }

    if err := pool.Ping(context.Background()); err != nil {
        pool.Close()
        return nil, err
    }

    return pool, nil
}

var (
    GLOBAL_DB *DB
    once     sync.Once// maek it so func is onlye execute once across all th threads and the program 
)

func InitDB() error {
    var initErr error

    once.Do(func() {
        pool, err := NewDbPool()
        if err != nil {
            initErr = err
            return
        }

        GLOBAL_DB = NewDB(pool)
    })

    return initErr
}


type UpstreamRepo struct {
    Pool *pgxpool.Pool
}

func NewUpstreamRepo(pool *pgxpool.Pool) *UpstreamRepo {
    return &UpstreamRepo{
        Pool: pool,
    }
}

func (repo *UpstreamRepo) GetLoadBalancingOptions(ctx context.Context, upstreamID string) (*models.LoadBalancingOptions, error) {
    query := `SELECT load_balancing FROM upstreams WHERE id = $1`

    var options models.LoadBalancingOptions

    err := repo.Pool.QueryRow(ctx, query, upstreamID).Scan(&options)
    if err != nil {
        return nil, fmt.Errorf("failed to get load balancing options: %w", err)
    }

    return &options, nil
}


type RouteRepo struct {
    Pool *pgxpool.Pool
}

func NewRouteRepo(pool *pgxpool.Pool) *RouteRepo {
    return &RouteRepo{
        Pool: pool,
    }
}
