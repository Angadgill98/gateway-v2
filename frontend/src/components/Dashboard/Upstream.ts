import { API } from "../../Api/Api";
import type { UpstreamInstance } from "../../Api/models";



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