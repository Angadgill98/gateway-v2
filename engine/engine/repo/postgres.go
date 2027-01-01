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
    DestinationRepo *DestinationRepo
}

func NewDB(pool *pgxpool.Pool) *DB {
    return &DB{
        Pool:         pool,
        UpstreamRepo: NewUpstreamRepo(pool),
        RouteRepo:    NewRouteRepo(pool),
        DestinationRepo: NewDestinationRepo(pool),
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

func (repo *UpstreamRepo) GetLoadBalancingOptionsByID(ctx context.Context, upstreamID string) (*models.LoadBalancingOptions, error) {
    query := `SELECT load_balancing FROM upstreams WHERE id = $1`

    var options models.LoadBalancingOptions

    err := repo.Pool.QueryRow(ctx, query, upstreamID).Scan(&options)
    if err != nil {
        return nil, fmt.Errorf("failed to get load balancing options: %w", err)
    }

    return &options, nil
}

func (repo *UpstreamRepo) GetLoadBalancingOptionsByIDs(ctx context.Context, upstreamIDs []string) (map[string]*models.LoadBalancingOptions, error) {
    query := `SELECT id, load_balancing FROM upstreams WHERE id = ANY($1)`

    rows, err := repo.Pool.Query(ctx, query, upstreamIDs)
    if err != nil {
        return nil, fmt.Errorf("failed to get load balancing options: %w", err)
    }
    defer rows.Close()

    options := make(map[string]*models.LoadBalancingOptions)

    for rows.Next() {
        var upstreamID string
        var option models.LoadBalancingOptions

        if err := rows.Scan(&upstreamID, &option); err != nil {
            return nil, fmt.Errorf("failed to scan load balancing options: %w", err)
        }

        options[upstreamID] = &option
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate load balancing options: %w", err)
    }

    return options, nil
}


type RouteRepo struct {
    Pool *pgxpool.Pool
}

func NewRouteRepo(pool *pgxpool.Pool) *RouteRepo {
    return &RouteRepo{
        Pool: pool,
    }
}




type DestinationRepo struct {
    Pool *pgxpool.Pool
}

func NewDestinationRepo(pool *pgxpool.Pool) *DestinationRepo {
    return &DestinationRepo{
        Pool: pool,
    }
}

func (repo *DestinationRepo) CountAllDestinations(ctx context.Context) (int, error) {
    var count int

    query := `SELECT COUNT(*) FROM destinations`

    err := repo.Pool.QueryRow(ctx, query).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count destinations: %w", err)
    }

    return count, nil
}

func (repo *DestinationRepo) GetAllDestinations(ctx context.Context, limit int, offset int) (map[string][]*models.UpstreamInstance, error) {
    query := `
        SELECT id, upstream_id, url, weight, healthy, active, health_check_route, health_check_interval
        FROM destinations
        ORDER BY id ASC
        LIMIT $1 OFFSET $2
    `

    rows, err := repo.Pool.Query(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to get destinations: %w", err)
    }
    defer rows.Close()

    destinations := make(map[string][]*models.UpstreamInstance)

    for rows.Next() {
        var dest models.UpstreamInstance

        err := rows.Scan(
            &dest.ID,
            &dest.UpstreamID,
            &dest.URL,
            &dest.Weight,
            &dest.Healthy,
            &dest.Active,
            &dest.HealthCheckRoute,
            &dest.HealthCheckInterval,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan destination: %w", err)
        }

        destinations[dest.UpstreamID] = append(destinations[dest.UpstreamID], &dest)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate destinations: %w", err)
    }

    return destinations, nil
}

func (repo *DestinationRepo) GetActiveHealthyDestinations(ctx context.Context, limit int, offset int) (map[string][]*models.UpstreamInstance, error) {
	query := `
    SELECT id, upstream_id, url, weight, healthy, active, health_check_route, health_check_interval
    FROM destinations
    WHERE active = TRUE AND healthy = TRUE
    ORDER BY upstream_id ASC, id ASC
    LIMIT $1 OFFSET $2
	`

    rows, err := repo.Pool.Query(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("failed to get active healthy destinations: %w", err)
    }
    defer rows.Close()

    destinations := make(map[string][]*models.UpstreamInstance)

    for rows.Next() {
        var destination models.UpstreamInstance
        var upstreamID string

        err := rows.Scan(
            &destination.ID,
            &upstreamID,
            &destination.URL,
            &destination.Weight,
            &destination.Healthy,
            &destination.Active,
            &destination.HealthCheckRoute,
            &destination.HealthCheckInterval,
        )
        if err != nil {
            return nil, fmt.Errorf("failed to scan destination: %w", err)
        }

        destinations[upstreamID] = append(destinations[upstreamID], &destination)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate destinations: %w", err)
    }

    return destinations, nil
}

func (repo *DestinationRepo) CountActiveHealthyDestinations(ctx context.Context) (int, error) {
    query := `SELECT COUNT(*) FROM destinations WHERE active = TRUE AND healthy = TRUE`

    var count int
    err := repo.Pool.QueryRow(ctx, query).Scan(&count)
    if err != nil {
        return 0, fmt.Errorf("failed to count active healthy destinations: %w", err)
    }

    return count, nil
}




func (repo *DestinationRepo) GetDestinationByID(ctx context.Context, destinationID string) (*models.UpstreamInstance, error) {
    query := `
        SELECT id, upstream_id, url, weight, healthy, active, health_check_route, health_check_interval
        FROM destinations
        WHERE id = $1
    `

    var destination models.UpstreamInstance

    err := repo.Pool.QueryRow(ctx, query, destinationID).Scan(
        &destination.ID,
        &destination.UpstreamID,
        &destination.URL,
        &destination.Weight,
        &destination.Healthy,
        &destination.Active,
        &destination.HealthCheckRoute,
        &destination.HealthCheckInterval,
    )

    if err != nil {
        return nil, fmt.Errorf("failed to get destination: %w", err)
    }

    return &destination, nil
}
