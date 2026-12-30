package repo

import (
	"backend/models"
	"context"
	"encoding/json"
	"fmt"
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

var (
    GLOBAL_DB *DB
    once     sync.Once// maek it so func is onlye execute once across all th threads and the program 
)

func InitDB(pool *pgxpool.Pool) {
    once.Do(func() {
        GLOBAL_DB = NewDB(pool)
    })
}

type UpstreamRepo struct {
    Pool *pgxpool.Pool
}

func NewUpstreamRepo(pool *pgxpool.Pool) *UpstreamRepo {
    return &UpstreamRepo{
        Pool: pool,
    }
}

func (repo *UpstreamRepo) CreateUpstream(ctx context.Context, name string, destinations []models.UpstreamInstance) (*models.Upstream, error) {
    destinationsJSON, err := json.Marshal(destinations)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal destinations: %w", err)
    }

    query := `
        INSERT INTO upstreams (name, destinations)
        VALUES ($1, $2)
        RETURNING id
    `

    upstream := &models.Upstream{}

    err = repo.Pool.QueryRow(ctx, query, name, destinationsJSON).Scan(&upstream.ID)
    if err != nil {
        return nil, fmt.Errorf("failed to create upstream: %w", err)
    }

    upstream.Name = name
    upstream.Destinations = destinations
    upstream.RouteIDs = []string{}

    return upstream, nil
}

func (repo *UpstreamRepo) UpdateUpstream(ctx context.Context, id string, name string, destinations []models.UpstreamInstance) (*models.Upstream, error) {
    destinationsJSON, err := json.Marshal(destinations)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal destinations: %w", err)
    }

    query := `
        UPDATE upstreams
        SET name = $2, destinations = $3
        WHERE id = $1
        RETURNING id
    `

    upstream := &models.Upstream{}

    err = repo.Pool.QueryRow(ctx, query, id, name, destinationsJSON).Scan(&upstream.ID)
    if err != nil {
        return nil, fmt.Errorf("failed to update upstream: %w", err)
    }

    upstream.Name = name
    upstream.Destinations = destinations
    upstream.RouteIDs = []string{}

    return upstream, nil
}

func (repo *UpstreamRepo) DeleteUpstream(ctx context.Context, id string) error {
    query := `
        DELETE FROM upstreams
        WHERE id = $1
    `

    result, err := repo.Pool.Exec(ctx, query, id)

    if err != nil {
        return fmt.Errorf("failed to delete upstream: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found")
    }

    return nil
}

func (repo *UpstreamRepo) RegisterRoute(ctx context.Context, upstreamID string, routeID string) error {
    query := `
        UPDATE upstreams
        SET route_ids = array_append(route_ids, $2::UUID)
        WHERE id = $1
    `

    result, err := repo.Pool.Exec(ctx, query, upstreamID, routeID)

    if err != nil {
        return fmt.Errorf("failed to register route: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found")
    }

    return nil
}

func (repo *UpstreamRepo) GetUpstreamByID(ctx context.Context, id string) (*models.Upstream, error) {
    query := `
        SELECT id, name, destinations
        FROM upstreams
        WHERE id = $1
    `

    upstream := &models.Upstream{}
    var destinationsJSON []byte

    err := repo.Pool.QueryRow(ctx, query, id).Scan(&upstream.ID, &upstream.Name, &destinationsJSON)
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream by ID: %w", err)
    }

    if err := json.Unmarshal(destinationsJSON, &upstream.Destinations); err != nil {
        return nil, fmt.Errorf("failed to unmarshal upstream destinations: %w", err)
    }

    upstream.RouteIDs = []string{}

    return upstream, nil
}

func (repo *UpstreamRepo) GetUpstreamByName(ctx context.Context, name string) (*models.Upstream, error) {
    query := `
        SELECT id, name, destinations
        FROM upstreams
        WHERE name = $1
    `

    upstream := &models.Upstream{}
    var destinationsJSON []byte

    err := repo.Pool.QueryRow(ctx, query, name).Scan(&upstream.ID, &upstream.Name, &destinationsJSON)
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream by name: %w", err)
    }

    if err := json.Unmarshal(destinationsJSON, &upstream.Destinations); err != nil {
        return nil, fmt.Errorf("failed to unmarshal upstream destinations: %w", err)
    }

    upstream.RouteIDs = []string{}

    return upstream, nil
}


type RouteRepo struct {
    Pool *pgxpool.Pool
}

func NewRouteRepo(pool *pgxpool.Pool) *RouteRepo {
    return &RouteRepo{
        Pool: pool,
    }
}

func (repo *RouteRepo) CreateRoute(ctx context.Context, upstreamID string, routeName string, path string, methods []string, opts models.RouteOptions) (*models.Route, error) {
    optsJSON, err := json.Marshal(opts)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal route options: %w", err)
    }

    query := `
        INSERT INTO routes (upstream_id, route_name, path, methods, opts)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING route_id
    `

    route := &models.Route{}

    err = repo.Pool.QueryRow(ctx, query, upstreamID, routeName, path, methods, optsJSON).Scan(&route.RouteID)
    if err != nil {
        return nil, fmt.Errorf("failed to create route: %w", err)
    }

    route.UpstreamID = upstreamID
    route.RouteName = routeName
    route.Path = path
    route.Methods = methods
    route.Opts = opts

    return route, nil
}

func (repo *RouteRepo) UpdateRoute(ctx context.Context, routeID string, upstreamID string, routeName string, path string, methods []string, opts models.RouteOptions) (*models.Route, error) {
    optsJSON, err := json.Marshal(opts)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal route options: %w", err)
    }

    query := `
        UPDATE routes
        SET upstream_id = $2, route_name = $3, path = $4, methods = $5, opts = $6
        WHERE route_id = $1
        RETURNING route_id
    `

    route := &models.Route{}

    err = repo.Pool.QueryRow(ctx, query, routeID, upstreamID, routeName, path, methods, optsJSON).Scan(&route.RouteID)
    if err != nil {
        return nil, fmt.Errorf("failed to update route: %w", err)
    }

    route.UpstreamID = upstreamID
    route.RouteName = routeName
    route.Path = path
    route.Methods = methods
    route.Opts = opts

    return route, nil
}

func (repo *RouteRepo) DeleteRoute(ctx context.Context, routeID string) error {
    query := `
        DELETE FROM routes
        WHERE route_id = $1
    `

    result, err := repo.Pool.Exec(ctx, query, routeID)

    if err != nil {
        return fmt.Errorf("failed to delete route: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("route not found")
    }

    return nil
}

func (repo *RouteRepo) GetRouteByID(ctx context.Context, routeID string) (*models.Route, error) {
    query := `
        SELECT route_id, upstream_id, route_name, path, methods
        FROM routes
        WHERE route_id = $1
    `

    route := &models.Route{}

    err := repo.Pool.QueryRow(ctx, query, routeID).Scan(&route.RouteID, &route.UpstreamID, &route.RouteName, &route.Path, &route.Methods)

    if err != nil {
        return nil, fmt.Errorf("failed to get route by ID: %w", err)
    }

    return route, nil
}

func (repo *RouteRepo) GetRoutesByUpstreamID(ctx context.Context, upstreamID string) ([]models.Route, error) {
    query := `
        SELECT route_id, upstream_id, route_name, path, methods
        FROM routes
        WHERE upstream_id = $1
    `

    rows, err := repo.Pool.Query(ctx, query, upstreamID)
    if err != nil {
        return nil, fmt.Errorf("failed to get routes by upstream ID: %w", err)
    }
    defer rows.Close()

    routes := []models.Route{}

    for rows.Next() {
        var route models.Route

        err := rows.Scan(&route.RouteID, &route.UpstreamID, &route.RouteName, &route.Path, &route.Methods)
        if err != nil {
            return nil, fmt.Errorf("failed to scan route: %w", err)
        }

        routes = append(routes, route)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate routes: %w", err)
    }

    return routes, nil
}

func (repo *RouteRepo) GetRouteByPath(ctx context.Context, upstreamID string, path string) (*models.Route, error) {
    query := `
        SELECT route_id, upstream_id, route_name, path, methods
        FROM routes
        WHERE upstream_id = $1 AND path = $2
    `

    route := &models.Route{}

    err := repo.Pool.QueryRow(ctx, query, upstreamID, path).Scan(&route.RouteID, &route.UpstreamID, &route.RouteName, &route.Path, &route.Methods)

    if err != nil {
        return nil, fmt.Errorf("failed to get route by path: %w", err)
    }

    return route, nil
}

