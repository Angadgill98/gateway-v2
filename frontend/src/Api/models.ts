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

export interface Upstream{}