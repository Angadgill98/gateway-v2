package repo

import (
	"backend/models"
	"context"
	"encoding/json"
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

func (repo *UpstreamRepo) CreateUpstream(ctx context.Context, name string) (*models.Upstream, error) {
    query := `
        INSERT INTO upstreams (name)
        VALUES ($1)
        RETURNING id, name, routes, load_balancing
    `

    upstream := &models.Upstream{}
    var routesJSON, loadBalancingJSON []byte

    err := repo.Pool.QueryRow(ctx, query, name).Scan(
        &upstream.ID,
        &upstream.Name,
        &routesJSON,
        &loadBalancingJSON,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to create upstream: %w", err)
    }

    if err := json.Unmarshal(routesJSON, &upstream.RouteIDs); err != nil {
        return nil, err
    }

    if err := json.Unmarshal(loadBalancingJSON, &upstream.LoadBalancing); err != nil {
        return nil, err
    }

    return upstream, nil
}

func (repo *UpstreamRepo) UpdateUpstream(ctx context.Context, upstream *models.Upstream) (*models.Upstream, error) {
    routesJSON, err := json.Marshal(upstream.RouteIDs)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal routes: %w", err)
    }

    loadBalancingJSON, err := json.Marshal(upstream.LoadBalancing)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal load balancing options: %w", err)
    }

    query := `
        UPDATE upstreams
        SET name = $2,
            routes = $3,
            load_balancing = $4
        WHERE id = $1
    `

    result, err := repo.Pool.Exec(ctx, query,
        upstream.ID,
        upstream.Name,
        routesJSON,
        loadBalancingJSON,
    )

    if err != nil {
        return nil, fmt.Errorf("failed to update upstream: %w", err)
    }

    if result.RowsAffected() == 0 {
        return nil, fmt.Errorf("upstream not found")
    }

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
        SET routes = routes || jsonb_build_array($2::TEXT)
        WHERE id = $1
        AND NOT routes @> jsonb_build_array($2::TEXT)
    `

    result, err := repo.Pool.Exec(ctx, query, upstreamID, routeID)
    if err != nil {
        return fmt.Errorf("failed to register route: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found or route already registered")
    }

    return nil
}

func (repo *UpstreamRepo) GetUpstreamByID(ctx context.Context, id string) (*models.Upstream, error) {
    query := `
        SELECT id, name, destinations, routes, load_balancing
        FROM upstreams
        WHERE id = $1
    `

    upstream := &models.Upstream{}
    var destinationsJSON, routesJSON, loadBalancingJSON []byte

    err := repo.Pool.QueryRow(ctx, query, id).Scan(
        &upstream.ID,
        &upstream.Name,
        &destinationsJSON,
        &routesJSON,
        &loadBalancingJSON,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream by ID: %w", err)
    }

    if err := json.Unmarshal(destinationsJSON, &upstream.DestinationIDs); err != nil {
        return nil, fmt.Errorf("failed to unmarshal destinations: %w", err)
    }

    if err := json.Unmarshal(routesJSON, &upstream.RouteIDs); err != nil {
        return nil, fmt.Errorf("failed to unmarshal routes: %w", err)
    }

    if err := json.Unmarshal(loadBalancingJSON, &upstream.LoadBalancing); err != nil {
        return nil, fmt.Errorf("failed to unmarshal load balancing options: %w", err)
    }

    return upstream, nil
}

func (repo *UpstreamRepo) GetUpstreamByName(ctx context.Context, name string) (*models.Upstream, error) {
    query := `
        SELECT id, name, destinations, routes, load_balancing
        FROM upstreams
        WHERE name = $1
    `

    upstream := &models.Upstream{}
    var destinationsJSON, routesJSON, loadBalancingJSON []byte

    err := repo.Pool.QueryRow(ctx, query, name).Scan(
        &upstream.ID,
        &upstream.Name,
        &destinationsJSON,
        &routesJSON,
        &loadBalancingJSON,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream by name: %w", err)
    }

    if err := json.Unmarshal(destinationsJSON, &upstream.DestinationIDs); err != nil {
        return nil, fmt.Errorf("failed to unmarshal destinations: %w", err)
    }

    if err := json.Unmarshal(routesJSON, &upstream.RouteIDs); err != nil {
        return nil, fmt.Errorf("failed to unmarshal routes: %w", err)
    }

    if err := json.Unmarshal(loadBalancingJSON, &upstream.LoadBalancing); err != nil {
        return nil, fmt.Errorf("failed to unmarshal load balancing options: %w", err)
    }

    return upstream, nil
}

func (repo *UpstreamRepo) GetAllUpstreams(ctx context.Context) ([]models.Upstream, error) {
    query := `
        SELECT id, name, destinations, routes, load_balancing
        FROM upstreams
    `

    rows, err := repo.Pool.Query(ctx, query)
    if err != nil {
        return nil, fmt.Errorf("failed to get upstreams: %w", err)
    }
    defer rows.Close()

    upstreams := []models.Upstream{}

    for rows.Next() {
        var upstream models.Upstream
        var destinationsJSON, routesJSON, loadBalancingJSON []byte

        if err := rows.Scan(
            &upstream.ID,
            &upstream.Name,
            &destinationsJSON,
            &routesJSON,
            &loadBalancingJSON,
        ); err != nil {
            return nil, fmt.Errorf("failed to scan upstream: %w", err)
        }

        if err := json.Unmarshal(destinationsJSON, &upstream.DestinationIDs); err != nil {
            return nil, fmt.Errorf("failed to unmarshal destinations: %w", err)
        }

        if err := json.Unmarshal(routesJSON, &upstream.RouteIDs); err != nil {
            return nil, fmt.Errorf("failed to unmarshal routes: %w", err)
        }

        if err := json.Unmarshal(loadBalancingJSON, &upstream.LoadBalancing); err != nil {
            return nil, fmt.Errorf("failed to unmarshal load balancing options: %w", err)
        }

        upstreams = append(upstreams, upstream)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate upstreams: %w", err)
    }

    return upstreams, nil
}


func (repo *UpstreamRepo) RegisterDestination(ctx context.Context, upstreamID string, destinationID string) error {
    query := `
        UPDATE upstreams
        SET destinations = destinations || jsonb_build_array($2::TEXT)
        WHERE id = $1
        AND NOT destinations @> jsonb_build_array($2::TEXT)
    `

    result, err := repo.Pool.Exec(ctx, query, upstreamID, destinationID)
    if err != nil {
        return fmt.Errorf("failed to register destination: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found or destination already registered")
    }

    return nil
}

func (repo *UpstreamRepo) UnregisterDestination(ctx context.Context, upstreamID string, destinationID string) error {
    query := `
        UPDATE upstreams
        SET destinations = destinations - $2
        WHERE id = $1
    `

    result, err := repo.Pool.Exec(ctx, query, upstreamID, destinationID)
    if err != nil {
        return fmt.Errorf("failed to unregister destination: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found")
    }

    return nil
}

func (repo *UpstreamRepo) UnregisterRoute(ctx context.Context, upstreamID string, routeID string) error {
    query := `
        UPDATE upstreams
        SET routes = routes - $2
        WHERE id = $1
    `

    result, err := repo.Pool.Exec(ctx, query, upstreamID, routeID)
    if err != nil {
        return fmt.Errorf("failed to unregister route: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("upstream not found")
    }

    return nil
}


//smalller 
func (repo *UpstreamRepo) UpdateUpstreamStrat(ctx context.Context, id string, algorithm string) (*models.Upstream, error) {
    upstream, err := repo.GetUpstreamByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("failed to get upstream: %w", err)
    }

    upstream.LoadBalancing.Algorithm = algorithm

    updated, err := repo.UpdateUpstream(ctx, upstream)
    if err != nil {
        return nil, fmt.Errorf("failed to update upstream strategy: %w", err)
    }

    return updated, nil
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

func (repo *RouteRepo) DeleteRoutesByUpstreamID(ctx context.Context, upstreamID string) error {
    query := `
        DELETE FROM routes
        WHERE upstream_id = $1
    `

    _, err := repo.Pool.Exec(ctx, query, upstreamID)
    if err != nil {
        return fmt.Errorf("failed to delete routes by upstream ID: %w", err)
    }

    return nil
}

func (repo *RouteRepo) DeleteRoutesByIDs(ctx context.Context, routeIDs []string) error {
    query := `
        DELETE FROM routes
        WHERE route_id = ANY($1)
    `

    _, err := repo.Pool.Exec(ctx, query, routeIDs)
    if err != nil {
        return fmt.Errorf("failed to delete routes by IDs: %w", err)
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






type DestinationRepo struct {
    Pool *pgxpool.Pool
}

func NewDestinationRepo(pool *pgxpool.Pool) *DestinationRepo {
    return &DestinationRepo{
        Pool: pool,
    }
}

func (repo *DestinationRepo) CreateDestination(ctx context.Context, upstreamID string, destination models.UpstreamInstance) (*models.UpstreamInstance, error) {
    query := `
        INSERT INTO destinations (
            upstream_id, url, weight, healthy, active, health_check_route, health_check_interval
        )
        VALUES ($1, $2, $3, $4, $5, $6, $7)
        RETURNING id
    `

    err := repo.Pool.QueryRow(
        ctx,
        query,
        upstreamID,
        destination.URL,
        destination.Weight,
        destination.Healthy,
        destination.Active,
        destination.HealthCheckRoute,
        destination.HealthCheckInterval,
    ).Scan(&destination.ID)

    if err != nil {
        return nil, fmt.Errorf("failed to create destination: %w", err)
    }

    destination.UpstreamID = upstreamID
    return &destination, nil
}

func (repo *DestinationRepo) UpdateDestination(ctx context.Context, upstreamID string, destination models.UpstreamInstance) (*models.UpstreamInstance, error) {
    query := `
        UPDATE destinations
        SET url = $3,
            weight = $4,
            healthy = $5,
            active = $6,
            health_check_route = $7,
            health_check_interval = $8
        WHERE id = $1 AND upstream_id = $2
    `

    result, err := repo.Pool.Exec(
        ctx,
        query,
        destination.ID,
        upstreamID,
        destination.URL,
        destination.Weight,
        destination.Healthy,
        destination.Active,
        destination.HealthCheckRoute,
        destination.HealthCheckInterval,
    )

    if err != nil {
        return nil, fmt.Errorf("failed to update destination: %w", err)
    }

    if result.RowsAffected() == 0 {
        return nil, fmt.Errorf("destination not found")
    }

    destination.UpstreamID = upstreamID
    return &destination, nil
}

func (repo *DestinationRepo) DeleteDestination(ctx context.Context, upstreamID string, destinationID string) error {
    query := `
        DELETE FROM destinations
        WHERE id = $1 AND upstream_id = $2
    `

    result, err := repo.Pool.Exec(ctx, query, destinationID, upstreamID)
    if err != nil {
        return fmt.Errorf("failed to delete destination: %w", err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("destination not found")
    }

    return nil
}

func (repo *DestinationRepo) DeleteDestinationsByUpstreamID(ctx context.Context, upstreamID string) error {
    query := `
        DELETE FROM destinations
        WHERE upstream_id = $1
    `

    _, err := repo.Pool.Exec(ctx, query, upstreamID)
    if err != nil {
        return fmt.Errorf("failed to delete upstream destinations: %w", err)
    }

    return nil
}

func (repo *DestinationRepo) GetDestinationsByUpstreamID(ctx context.Context, upstreamID string) ([]models.UpstreamInstance, error) {
    query := `
        SELECT id, upstream_id, url, weight, healthy, active, health_check_route, health_check_interval
        FROM destinations
        WHERE upstream_id = $1
    `

    rows, err := repo.Pool.Query(ctx, query, upstreamID)
    if err != nil {
        return nil, fmt.Errorf("failed to get destinations: %w", err)
    }
    defer rows.Close()

    destinations := make([]models.UpstreamInstance, 0)

    for rows.Next() {
        var destination models.UpstreamInstance

        err := rows.Scan(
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
            return nil, fmt.Errorf("failed to scan destination: %w", err)
        }

        destinations = append(destinations, destination)
    }

    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("failed to iterate destinations: %w", err)
    }

    return destinations, nil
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