export interface GetUpstreamsListResponse {
    id: string;
    name: string;
}

export interface GetUpstreamByIDResponse {
    upstream: Upstream;
}

export interface Response<T> {
    success: boolean;
    data?: T;
    error?: string;
}

export interface Upstream {
    id: string;
    name: string;
    destinations: UpstreamInstance[];
    route_ids: string[];
    load_balancing: LoadBalancingOptions;
}

export interface UpstreamInstance {
    id: string;
    url: string;
    weight: number;
    healthy: boolean;
    health_check_route: string;
    health_check_interval: number;
}

export interface LoadBalancingOptions {
    algorithm: string;
}

export interface Route {
    route_id: string;
    upstream_id: string;
    route_name: string;
    path: string;
    methods: string[];
    opts: RouteOptions;
}

export interface RouteOptions {
    matching: MatchingOptions;
    authentication: AuthenticationOptions;
    rate_limit: RateLimitOptions;
    cors: CORSOptions;
}

export interface MatchingOptions {
    type: string;
}

export interface AuthenticationOptions {
    enabled: boolean;
    type: string;
    header: string;
    jwt_config?: JwtConfig;
    api_key_config?: APIKeyConfig;
}

export interface JwtConfig {
    key: string;
}

export interface APIKeyConfig {
    key: string;
}

export interface CORSOptions {
    enabled: boolean;
    allowed_origins: string[];
    allowed_methods: string[];
    allowed_headers: string[];
    allow_credentials: boolean;
}

export interface RateLimitOptions {
    enabled: boolean;
    capacity: number;
    refill_rate: number;
    identifier: string;
}

export interface TokenBucket {
    capacity: number;
    current: number;
    refill_rate: number;
    last_refill: string;
}

export interface ReqInfo {
    upstream_name: string;
    route: string;
    method: string;
    query: Record<string, string[]>;
    headers: Record<string, string>;
}