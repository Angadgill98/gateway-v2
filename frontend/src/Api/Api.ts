import type {
    GetUpstreamByIDResponse,
    GetUpstreamsListResponse,
    Response,
    Route,
    RuntimeEvent,
    UpstreamInstance,
} from "./models";

class Api {
    private url: string;
    Upstreams: Upstreams;

    constructor(url: string) {
        this.url = url;
        this.Upstreams = new Upstreams(this.url);
    }
}

class Upstreams {
    private url: string;

    constructor(url: string) {
        this.url = url + "/api";
    }

    async FetchUpstreamList(): Promise<Response<GetUpstreamsListResponse[]>> {
        const response = await fetch(`${this.url}/get-upstreams-list`, {
            method: "GET",
        });

        return await response.json() as Response<GetUpstreamsListResponse[]>;
    }

    async CreateUpstream(name: string): Promise<Response<GetUpstreamsListResponse>> {
        const response = await fetch(`${this.url}/create-upstream`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ name }),
        });

        return await response.json() as Response<GetUpstreamsListResponse>;
    }

    async FetchUpstreamByID(id: string): Promise<Response<GetUpstreamByIDResponse>> {
        const response = await fetch(`${this.url}/get-upstream`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id }),
        });

        return await response.json() as Response<GetUpstreamByIDResponse>;
    }

    async DeleteUpstream(id: string): Promise<Response<{ message: string }>> {
        const response = await fetch(`${this.url}/delete-upstream`, {
            method: "DELETE",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ id }),
        });

        return await response.json() as Response<{ message: string }>;
    }

    async UpdateUpstreamStrat(upstream_id: string, algorithm: string): Promise<Response<null>> {
        const response = await fetch(`${this.url}/update-upstream-strat`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, algorithm }),
        });

        return await response.json() as Response<null>;
    }

    // Destinations

    async FetchDestinations(upstream_id: string): Promise<Response<UpstreamInstance[]>> {
        const response = await fetch(`${this.url}/get-all-destinations`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id }),
        });

        return await response.json() as Response<UpstreamInstance[]>;
    }

    async FetchDestinationByID(destination_id: string): Promise<Response<UpstreamInstance>> {
        const response = await fetch(`${this.url}/get-destination`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ destination_id }),
        });

        return await response.json() as Response<UpstreamInstance>;
    }

    async AddDestination(upstream_id: string, destination: Omit<UpstreamInstance, "id">): Promise<Response<UpstreamInstance>> {
        const response = await fetch(`${this.url}/add-destination`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, destination }),
        });

        return await response.json() as Response<UpstreamInstance>;
    }

    async DeleteDestination(upstream_id: string, destination_id: string): Promise<Response<null>> {
        const response = await fetch(`${this.url}/delete-destination`, {
            method: "DELETE",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, destination_id }),
        });

        return await response.json() as Response<null>;
    }

    async UpdateDestination(upstream_id: string, destination: UpstreamInstance): Promise<Response<UpstreamInstance>> {
        const response = await fetch(`${this.url}/update-destination`, {
            method: "PUT",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, destination }),
        });

        return await response.json() as Response<UpstreamInstance>;
    }

    // Routes

    async FetchRoutes(upstream_id: string): Promise<Response<Route[]>> {
        const response = await fetch(`${this.url}/get-all-routes`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id }),
        });

        return await response.json() as Response<Route[]>;
    }

    async AddRoute(upstream_id: string, route: Omit<Route, "route_id" | "upstream_id">): Promise<Response<string>> {
        const response = await fetch(`${this.url}/create-route`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, route }),
        });

        return await response.json() as Response<string>;
    }

    async GetRoute(route_id: string): Promise<Response<Route>> {
        const response = await fetch(`${this.url}/get-route`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ route_id }),
        });

        return await response.json() as Response<Route>;
    }

    async DeleteRoute(upstream_id: string, route_id: string): Promise<Response<null>> {
        const response = await fetch(`${this.url}/delete-route`, {
            method: "DELETE",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, route_id }),
        });

        return await response.json() as Response<null>;
    }

    async UpdateRoute(upstream_id: string, route: Route): Promise<Response<Route>> {
        const response = await fetch(`${this.url}/update-route`, {
            method: "PUT",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ upstream_id, route }),
        });

        return await response.json() as Response<Route>;
    }

    //events
    async SendEvent(event: RuntimeEvent): Promise<Response<string>> {
        const response = await fetch(`${this.url}/send_event`, {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify(event),
        });
    
        return await response.json() as Response<string>;
    }
  
}

export const API = new Api("http://localhost:8080");