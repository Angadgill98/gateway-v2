import type { GetUpstreamByIDResponse, GetUpstreamsListResponse, Response } from "./models";

class Api {
  private url: string;
  Upstreams:Upstreams

  constructor(url: string) {
    this.url = url;
    this.Upstreams=new Upstreams(this.url);
  }

}

class Upstreams {
  private url: string;

  constructor(url: string) {
    this.url = url+"/api";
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
          headers: {
              "Content-Type": "application/json",
          },
          body: JSON.stringify({ name }),
      });
  
      return await response.json() as Response<GetUpstreamsListResponse>;
  }
  
  async FetchUpstreamByID(id: string): Promise<Response<GetUpstreamByIDResponse>> {
      const response = await fetch(`${this.url}/get`, {
          method: "POST",
          headers: {
              "Content-Type": "application/json",
          },
          body: JSON.stringify({ id }),
      });

      return await response.json() as Response<GetUpstreamByIDResponse>;
  }

  async DeleteUpstream(id: string): Promise<Response<{ message: string }>> {
      const response = await fetch(`${this.url}/delete-upstream`, {
          method: "DELETE",
          headers: {
              "Content-Type": "application/json",
          },
          body: JSON.stringify({ id }),
      });

      return await response.json() as Response<{ message: string }>;
  }

  
}


export const API = new Api("http://localhost:8080");