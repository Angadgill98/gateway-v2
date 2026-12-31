import { API } from "../../Api/Api";
import type { GetUpstreamsListResponse, Upstream } from "../../Api/models";

export async function FetchUpstreamsList(): Promise<GetUpstreamsListResponse[]> {
  console.log("[FetchUpstreamsList] Starting API call");

  try {
    console.log("[FetchUpstreamsList] Arguments: None");

    const response = await API.Upstreams.FetchUpstreamList();

    console.log("[FetchUpstreamsList] API response:", response);

    if (!response.success || !response.data) {
      console.error("[FetchUpstreamsList] API failed:", response.error);
      console.log("[FetchUpstreamsList] Returning: []");
      return [];
    }

    console.log("[FetchUpstreamsList] Returning upstream list:", response.data);
    return response.data;

  } catch (error) {
    console.error("[FetchUpstreamsList] Exception:", error);
    console.log("[FetchUpstreamsList] Returning: []");
    return [];
  }
}

export async function DeleteUpstream(id: string): Promise<boolean> {
  console.log("[DeleteUpstream] Starting API call");
  console.log("[DeleteUpstream] Arguments:", { id });

  try {
    const response = await API.Upstreams.DeleteUpstream(id);

    console.log("[DeleteUpstream] API response:", response);

    if (!response.success) {
      console.error("[DeleteUpstream] API failed:", response.error);
      console.log("[DeleteUpstream] Returning: false");
      return false;
    }

    console.log("[DeleteUpstream] Returning: true");
    return true;

  } catch (error) {
    console.error("[DeleteUpstream] Exception:", error);
    console.log("[DeleteUpstream] Returning: false");
    return false;
  }
}

export async function FetchUpstreamByID(id: string): Promise<Upstream | null> {
  console.log("[FetchUpstreamByID] Starting API call");
  console.log("[FetchUpstreamByID] Arguments:", { id });

  try {
    const response = await API.Upstreams.FetchUpstreamByID(id);

    console.log("[FetchUpstreamByID] API response:", response);

    if (!response.success || !response.data) {
      console.error("[FetchUpstreamByID] API failed:", response.error);
      console.log("[FetchUpstreamByID] Returning: null");
      return null;
    }

    console.log("[FetchUpstreamByID] Returning upstream:", response.data.upstream);
    return response.data.upstream;

  } catch (error) {
    console.error("[FetchUpstreamByID] Exception:", error);
    console.log("[FetchUpstreamByID] Returning: null");
    return null;
  }
}

export async function CreateUpstream(name: string): Promise<GetUpstreamsListResponse | null> {
  console.log("[CreateUpstream] Starting API call");
  console.log("[CreateUpstream] Arguments:", { name });

  try {
    const response = await API.Upstreams.CreateUpstream(name);

    console.log("[CreateUpstream] API response:", response);

    if (!response.success || !response.data) {
      console.error("[CreateUpstream] API failed:", response.error);
      console.log("[CreateUpstream] Returning: null");
      return null;
    }

    console.log("[CreateUpstream] Created upstream:", response.data);
    return response.data;

  } catch (error) {
    console.error("[CreateUpstream] Exception:", error);
    console.log("[CreateUpstream] Returning: null");
    return null;
  }
}