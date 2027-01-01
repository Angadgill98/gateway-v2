
export interface GetUpstreamsListResponse {
    id: string;
    name: string;
}

export interface GetUpstreamByIDResponse {
    upstream: Upstream;
    destinations: UpstreamInstance[];
}

export interface Response<T> {
    success: boolean;
    data?: T;
    error?: string;
}

export interface Upstream {
    id: string;
    name: string;
    destination_ids: string[];
    route_ids: string[];
    load_balancing: LoadBalancingOptions;
}

export interface UpstreamInstance {
    id: string;
    upstream_id: string;
    url: string;
    weight: number;
    healthy: boolean;
    active: boolean;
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
    body?: ReadableStream<Uint8Array> | null;
}

// Destination requests

export interface GetDestinationByIDRequest {
    destination_id: string;
}

export interface GetAllDestinationsRequest {
    upstream_id: string;
}

export interface GetAllRoutesRequest {
    upstream_id: string;
}

export interface AddDestinationRequest {
    upstream_id: string;
    destination: UpstreamInstance;
}

export interface UpdateDestinationRequest {
    upstream_id: string;
    destination: UpstreamInstance;
}

export interface DeleteDestinationRequest {
    upstream_id: string;
    destination_id: string;
}

















export type EventType = "created" | "updated" | "deleted";

export type EventCategory = "destination";

export interface RuntimeEvent {
    category: EventCategory;
    destination_event?: DestinationEvent;
}

export interface DestinationEvent {
    type: EventType;
    create_event?: DestinationCreateEvent;
    update_event?: DestinationUpdateEvent;
    delete_event?: DestinationDeleteEvent;
}

export interface DestinationCreateEvent {
    destination_id: string;
}

export interface DestinationUpdateEvent {
    old: UpstreamInstance;
    new: UpstreamInstance;
}

export interface DestinationDeleteEvent {
    destination_id: string;
    upstream_id: string;
}