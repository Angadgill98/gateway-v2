import React, { memo, useEffect, useRef, useState } from "react";
import { CreateUpstream, FetchUpstreamsList } from "./sidebar";
import type { GetUpstreamsListResponse } from "../../Api/models";
import { API } from "../../Api/Api";

export const Sidebar = () => {
  const [upstreams_list, setlist] = useState<GetUpstreamsListResponse[]>([]);

  useEffect(() => {
    let fetch = async () => {
      let list = await FetchUpstreamsList();
      setlist(list);
    };
    fetch();
  }, []);

  let delete_upstreamm = async (id: string) => {
    let success = await API.Upstreams.DeleteUpstream(id);

    if (!success) {
      return;
    }

    setlist((prev) => prev.filter((upstream) => upstream.id !== id));
  };

  let upstream_name_input=useRef<HTMLInputElement>(null);
  let add_upstream = async () => {
    let name = upstream_name_input.current?.value.trim();
    
    if (!name) return;

    let upstream = await CreateUpstream(name);

    if (!upstream) return;

    setlist(prev => [...prev, upstream]);

    upstream_name_input.current!.value = "";
  }
  
  return (
    <div>
      <div>
        <input ref={upstream_name_input} type="text" placeholder="Enter Upstream" />
        <button onClick={() => {add_upstream()}}>add</button>
      </div>

      <ul>
        {upstreams_list.length > 0 ? (
          upstreams_list.map((upstream) => (
            <Upstream_list_item_template
              key={upstream.id}
              upstream={upstream}
              delete_upstream={delete_upstreamm}
            />
          ))
        ) : (
          <p>No items in the list</p>
        )}
      </ul>
    </div>
  );
};

const Upstream_list_item_template = memo(({upstream,delete_upstream,}: {upstream: GetUpstreamsListResponse;delete_upstream: (id: string) => void;}) => {
    return (
      <li>
        <p>{upstream.name}</p>
        <p>{upstream.id}</p>
        <button
          onClick={() => {
            delete_upstream(upstream.id);
          }}
        >
          delete
        </button>
      </li>
    );
  },
);
