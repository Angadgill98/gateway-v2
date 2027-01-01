import { API } from "../../Api/Api";
import type { DestinationCreateEvent, DestinationDeleteEvent, DestinationEvent, DestinationUpdateEvent, EventType, Route, RuntimeEvent, UpstreamInstance } from "../../Api/models";

export async function ChangeStartegy(upstream_id: string, new_strat: string): Promise<boolean> {
    console.log("[ChangeStartegy] Starting API call", { upstream_id, new_strat });

    try {
        const response = await API.Upstreams.UpdateUpstreamStrat(upstream_id, new_strat);

        console.log("[ChangeStartegy] API response:", response);

        if (!response.success) {
            console.error("[ChangeStartegy] Failed:", response.error);
            return false;
        }

        console.log("[ChangeStartegy] Strategy updated successfully");
        return true;
    } catch (error) {
        console.error("[ChangeStartegy] Exception:", error);
        return false;
    }
}

export async function FetchDestinations(upstream_id: string): Promise<UpstreamInstance[] | null> {
    console.log("[FetchDestinations] Starting API call", { upstream_id });

    try {
        const response = await API.Upstreams.FetchDestinations(upstream_id);

        console.log("[FetchDestinations] API response:", response);

        if (!response.success || !response.data) {
            console.error("[FetchDestinations] Failed:", response.error);
            return null;
        }

        console.log("[FetchDestinations] Destinations fetched successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[FetchDestinations] Exception:", error);
        return null;
    }
}

export async function FetchDestinationByID(destination_id: string): Promise<UpstreamInstance | null> {
    console.log("[FetchDestinationByID] Starting API call", { destination_id });

    try {
        const response = await API.Upstreams.FetchDestinationByID(destination_id);

        console.log("[FetchDestinationByID] API response:", response);

        if (!response.success || !response.data) {
            console.error("[FetchDestinationByID] Failed:", response.error);
            return null;
        }

        console.log("[FetchDestinationByID] Destination fetched successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[FetchDestinationByID] Exception:", error);
        return null;
    }
}

export async function AddDestination(upstream_id: string, destination: Omit<UpstreamInstance, "id">): Promise<UpstreamInstance | null> {
    console.log("[AddDestination] Starting API call", { upstream_id, destination });

    try {
        const response = await API.Upstreams.AddDestination(upstream_id, destination);

        console.log("[AddDestination] API response:", response);

        if (!response.success || !response.data) {
            console.error("[AddDestination] Failed:", response.error);
            return null;
        }

        console.log("[AddDestination] Destination added successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[AddDestination] Exception:", error);
        return null;
    }
}

export async function DeleteDestination(upstream_id: string, destination_id: string): Promise<boolean> {
    console.log("[DeleteDestination] Starting API call", { upstream_id, destination_id });

    try {
        const response = await API.Upstreams.DeleteDestination(upstream_id, destination_id);

        console.log("[DeleteDestination] API response:", response);

        if (!response.success) {
            console.error("[DeleteDestination] Failed:", response.error);
            return false;
        }

        console.log("[DeleteDestination] Destination deleted successfully");
        return true;
    } catch (error) {
        console.error("[DeleteDestination] Exception:", error);
        return false;
    }
}

export async function UpdateDestiantion(upstream_id: string, destination: UpstreamInstance): Promise<boolean> {
    console.log("[UpdateDestiantion] Starting API call", { upstream_id, destination });

    try {
        const response = await API.Upstreams.UpdateDestination(upstream_id, destination);

        console.log("[UpdateDestiantion] API response:", response);

        if (!response.success) {
            console.error("[UpdateDestiantion] Failed:", response.error);
            return false;
        }

        console.log("[UpdateDestiantion] Destination updated successfully");
        return true;
    } catch (error) {
        console.error("[UpdateDestiantion] Exception:", error);
        return false;
    }
}

export async function FetchRoutes(upstream_id: string): Promise<Route[] | null> {
    console.log("[FetchRoutes] Starting API call", { upstream_id });

    try {
        const response = await API.Upstreams.FetchRoutes(upstream_id);

        console.log("[FetchRoutes] API response:", response);

        if (!response.success || !response.data) {
            console.error("[FetchRoutes] Failed:", response.error);
            return null;
        }

        console.log("[FetchRoutes] Routes fetched successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[FetchRoutes] Exception:", error);
        return null;
    }
}

export async function AddRoute(upstream_id: string, route: Omit<Route, "route_id" | "upstream_id">): Promise<string | null> {
    console.log("[AddRoute] Starting API call", { upstream_id, route });

    try {
        const response = await API.Upstreams.AddRoute(upstream_id, route);

        console.log("[AddRoute] API response:", response);

        if (!response.success || !response.data) {
            console.error("[AddRoute] Failed:", response.error);
            return null;
        }

        console.log("[AddRoute] Route created successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[AddRoute] Exception:", error);
        return null;
    }
}

export async function GetRoute(route_id: string): Promise<Route | null> {
    console.log("[GetRoute] Starting API call", { route_id });

    try {
        const response = await API.Upstreams.GetRoute(route_id);

        console.log("[GetRoute] API response:", response);

        if (!response.success || !response.data) {
            console.error("[GetRoute] Failed:", response.error);
            return null;
        }

        console.log("[GetRoute] Route fetched successfully:", response.data);
        return response.data;
    } catch (error) {
        console.error("[GetRoute] Exception:", error);
        return null;
    }
}

export async function DeleteRoute(upstream_id: string, route_id: string): Promise<boolean> {
    console.log("[DeleteRoute] Starting API call", { upstream_id, route_id });

    try {
        const response = await API.Upstreams.DeleteRoute(upstream_id, route_id);

        console.log("[DeleteRoute] API response:", response);

        if (!response.success) {
            console.error("[DeleteRoute] Failed:", response.error);
            return false;
        }

        console.log("[DeleteRoute] Route deleted successfully");
        return true;
    } catch (error) {
        console.error("[DeleteRoute] Exception:", error);
        return false;
    }
}

export async function UpdateRoute(upstream_id: string, route: Route): Promise<boolean> {
    console.log("[UpdateRoute] Starting API call", { upstream_id, route });

    try {
        const response = await API.Upstreams.UpdateRoute(upstream_id, route);

        console.log("[UpdateRoute] API response:", response);

        if (!response.success || !response.data) {
            console.error("[UpdateRoute] Failed:", response.error);
            return false;
        }

        console.log("[UpdateRoute] Route updated successfully:", response.data);
        return true;
    } catch (error) {
        console.error("[UpdateRoute] Exception:", error);
        return false;
    }
}

export function CreateDestinationEvent(destination_id: string): RuntimeEvent {
    const createEvent: DestinationCreateEvent = {
        destination_id: destination_id,
    };

    const destinationEvent: DestinationEvent = {
        type: "created",
        create_event: createEvent,
    };

    const runtimeEvent: RuntimeEvent = {
        category: "destination",
        destination_event: destinationEvent,
    };

    return runtimeEvent;
}

export function DeleteDestinationEvent(destination_id: string, upstream_id: string): RuntimeEvent {
    const deleteEvent: DestinationDeleteEvent = {
        destination_id,
        upstream_id,
    };

    const destinationEvent: DestinationEvent = {
        type: "deleted",
        delete_event: deleteEvent,
    };

    const runtimeEvent: RuntimeEvent = {
        category: "destination",
        destination_event: destinationEvent,
    };

    return runtimeEvent;
}

export function UpdateDestinationEvent(oldInstance: UpstreamInstance, newInstance: UpstreamInstance): RuntimeEvent {
    const updateEvent: DestinationUpdateEvent = {
        old: oldInstance,
        new: newInstance,
    };

    const destinationEvent: DestinationEvent = {
        type: "updated",
        update_event: updateEvent,
    };

    const runtimeEvent: RuntimeEvent = {
        category: "destination",
        destination_event: destinationEvent,
    };

    return runtimeEvent;
}

export async function SendRuntimeEvent(event: RuntimeEvent): Promise<boolean> {
    console.log("[SendRuntimeEvent] Starting API call", { event });

    try {
        const response = await API.Upstreams.SendEvent(event);

        console.log("[SendRuntimeEvent] API response:", response);

        if (!response.success) {
            console.error("[SendRuntimeEvent] Failed:", response.error);
            return false;
        }

        console.log("[SendRuntimeEvent] Event sent successfully");
        return true;
    } catch (error) {
        console.error("[SendRuntimeEvent] Exception:", error);
        return false;
    }
}