import React, { memo, useEffect, useState } from "react";
import { useGlobalStore } from "../../store/global";
import { AddDestination, AddRoute, ChangeStartegy, CreateDestinationEvent, DeleteDestination, DeleteRoute, FetchDestinations, GetRoute, SendRuntimeEvent, UpdateDestiantion, UpdateRoute } from "./Upstream";
import type { LoadBalancingOptions, Route, UpstreamInstance } from "../../Api/models";
import { API } from "../../Api/Api";

export const Dashboard = () => {
  let upstream = useGlobalStore((state) => state.selected_upstream);
  let update_selected_store = useGlobalStore(
    (state) => state.update_selected_store,
  );

  return (
    <>
      {upstream === null ? (
        <p>no upstream selected</p>
      ) : (
        <div>
          <h2>{upstream.name}</h2>

          <StartegySelectTemplate
            upstream_id={upstream.id}
            load_balancing_options={upstream.load_balancing}
          />

            <InstancesTempalte upstream_id={upstream.id} instances_ids={upstream.destination_ids} />

            <RoutesTemplate upstream_id={upstream.id} route_ids={upstream.route_ids} />
        </div>
      )}
    </>
  );
};

const StartegySelectTemplate = memo(({upstream_id,load_balancing_options,}: {upstream_id: string;load_balancing_options: LoadBalancingOptions;}) => {
    let update_selected_store = useGlobalStore(
      (state) => state.update_selected_store,
    );
    let get_selected_upstream = useGlobalStore(
      (state) => state.get_selected_upstream,
    );
    let handleStratChange = async (new_strat: string) => {
      let ok = await ChangeStartegy(upstream_id, new_strat);

      if (!ok) {
        console.log("Failed to update strategy");
        return;
      }
      let upstream = get_selected_upstream();
      if (upstream === null) {
        console.log("No upstream selected");
        return;
      }
      upstream.load_balancing.algorithm = new_strat;
      update_selected_store(upstream);

      console.log("Strategy updated successfully");
    };
    return (
      <select
        value={load_balancing_options.algorithm ?? "round_robin"}
        onChange={(e) => {
          handleStratChange(e.target.value);
        }}
      >
        <option value="round_robin">Round Robin (Default)</option>
        <option value="weighted_round_robin">Weighted Round Robin</option>
      </select>
    );
  },
);

const InstancesTempalte = memo(({ upstream_id, instances_ids }: {upstream_id: string;instances_ids: string[]}) => {
  let [showmodal, setshow] = useState(false)
  let [instances,setInstances]=useState<UpstreamInstance[]>([])
  useEffect(() => {
    const temp = async () => {
        const destinations = await FetchDestinations(upstream_id);

        if (destinations) {
            setInstances(destinations);
        }
    };
    temp()
  },[upstream_id, instances_ids])

  let handleAddDest = () => {
    console.log("asd")
    setshow(true)
  };
  return (
    <>
      <button onClick={() => { handleAddDest() }}>Add destination</button>
      {showmodal ? <AddDestinationModal upstream_id={ upstream_id } setshow={setshow} />:<></>}
      <ul>
        {instances.length > 0 ?
          instances.map((instance) => (
            <DestinationTemplate key={instance.id} upstream_id={upstream_id} instance={instance}/>            
          ))
          : <p>No destinations</p>
        }
      </ul>
      
    </>
  );
});

// const AddDestinationModal = ({ upstream_id,setshow }: { upstream_id: string,setshow: React.Dispatch<React.SetStateAction<boolean>>}) => {
//   let [instance, setInstance] = useState<UpstreamInstance>({
//     id:"tempid",
//     url: "",
//     weight: 1,
//     upstream_id,
//     healthy: true,
//     active:false,
//     health_check_route: "",
//     health_check_interval: 30,
//   });
//   let update_selected_store = useGlobalStore(
//     (state) => state.update_selected_store,
//   );
//   let get_selected_upstream = useGlobalStore(
//     (state) => state.get_selected_upstream,
//   );

  
//   let handleSubmit = async () => {
//     if (
//       !instance.url.trim() ||
//       !instance.health_check_route.trim() ||
//       instance.weight <= 0 ||
//       instance.health_check_interval <= 0
//     ) {
//       console.log("Please fill all required fields with valid values");
//       return;
//     }

//     const result = await AddDestination(upstream_id, instance);

//     if (!result) {
//       console.log("Failed to add destination");
//       return;
//     }

//     let upstream = get_selected_upstream();
//     if (upstream === null) {
//       console.log("No upstream selected");
//       return;
//     }
//     update_selected_store({
//       ...upstream,
//       destination_ids: [...upstream.destination_ids, result.id],
//     });

//     setshow(false);
//     console.log("Destination added:", result);
//   };
  
//   return (
//     <div className="modal-overlay">
//       <div className="modal">
//         <h2>Add destination</h2>

//         <input
//           placeholder="Destination URL"
//           value={instance.url}
//           onChange={(e) => setInstance({ ...instance, url: e.target.value })}
//         />

//         <input
//           type="number"
//           placeholder="Weight"
//           value={instance.weight}
//           onChange={(e) =>
//             setInstance({ ...instance, weight: Number(e.target.value) })
//           }
//         />

//         <input
//           placeholder="Health check route"
//           value={instance.health_check_route}
//           onChange={(e) =>
//             setInstance({ ...instance, health_check_route: e.target.value })
//           }
//         />

//         <input
//           type="number"
//           placeholder="Health check interval (seconds)"
//           value={instance.health_check_interval}
//           onChange={(e) =>
//             setInstance({
//               ...instance,
//               health_check_interval: Number(e.target.value),
//             })
//           }
//         />

//         <label>
//           <input
//             type="checkbox"
//             checked={instance.healthy}
//             onChange={(e) =>
//               setInstance({ ...instance, healthy: e.target.checked })
//             }
//           />
//           Healthy
//         </label>

//         <button onClick={handleSubmit}>Add</button>
//       </div>
//     </div>
//   );
// };

const AddDestinationModal = ({ upstream_id, setshow }: { upstream_id: string; setshow: React.Dispatch<React.SetStateAction<boolean>> }) => {
  const [instance, setInstance] = useState<UpstreamInstance>({
    id: "tempid",
    upstream_id,
    url: "",
    weight: 1,
    healthy: true,
    active: false,
    health_check_route: "",
    health_check_interval: 30,
  });

  const update_selected_store = useGlobalStore(
    (state) => state.update_selected_store,
  );

  const get_selected_upstream = useGlobalStore(
    (state) => state.get_selected_upstream,
  );

  const handleSubmit = async () => {
    if (
      !instance.url.trim() ||
      !instance.health_check_route.trim() ||
      instance.weight <= 0 ||
      instance.health_check_interval <= 0
    ) {
      console.log("Please fill all required fields with valid values");
      return;
    }

    const result = await AddDestination(upstream_id, instance);

    if (!result) {
      console.log("Failed to add destination");
      return;
    }

    const upstream = get_selected_upstream();

    if (upstream === null) {
      console.log("No upstream selected");
      return;
    }

    update_selected_store({
      ...upstream,
      destination_ids: [...upstream.destination_ids, result.id],
    });
    console.log("Destination added:", result);


    
    const event = CreateDestinationEvent(result.id);
    const success = await SendRuntimeEvent(event);
    
    if (!success) {
        console.error("Failed to send destination creation event");
        return;
    }

    
    setshow(false);
  };

  return (
    <div className="modal-overlay">
      <div className="modal">
        <h2>Add destination</h2>

        <input
          placeholder="Destination URL"
          value={instance.url}
          onChange={(e) =>
            setInstance({ ...instance, url: e.target.value })
          }
        />

        <input
          type="number"
          placeholder="Weight"
          value={instance.weight}
          onChange={(e) =>
            setInstance({
              ...instance,
              weight: Number(e.target.value),
            })
          }
        />

        <input
          placeholder="Health check route"
          value={instance.health_check_route}
          onChange={(e) =>
            setInstance({
              ...instance,
              health_check_route: e.target.value,
            })
          }
        />

        <input
          type="number"
          placeholder="Health check interval (seconds)"
          value={instance.health_check_interval}
          onChange={(e) =>
            setInstance({
              ...instance,
              health_check_interval: Number(e.target.value),
            })
          }
        />

        <label>
          <input
            type="checkbox"
            checked={instance.active}
            onChange={(e) =>
              setInstance({
                ...instance,
                active: e.target.checked,
              })
            }
          />
          Active
        </label>

        <button onClick={handleSubmit}>Add</button>
      </div>
    </div>
  );
};

const DestinationTemplate = memo(({ upstream_id, instance }: { upstream_id: string, instance: UpstreamInstance }) => {
    const [isEditing, setIsEditing] = useState(false);
    const [Instance, setInstance] = useState<UpstreamInstance>(instance);
    let update_selected_store = useGlobalStore(
      (state) => state.update_selected_store,
    );
    let get_selected_upstream = useGlobalStore(
      (state) => state.get_selected_upstream,
    );
    const handleDelete = async () => {
        const ok = await DeleteDestination(upstream_id, instance.id);

        if (!ok) {
            console.log("Failed to delete destination");
            return;
        }

        const upstream = get_selected_upstream();
       
        if (!upstream || upstream.id !== upstream_id) {
            console.log("No matching upstream selected");
            return;
        }

        update_selected_store({
            ...upstream,
            destination_ids: upstream.destination_ids.filter(
                (id) => id !== instance.id
            ),
        });
    };

    const handleEdit = () => {
        setInstance({ ...instance });
        setIsEditing(true);
    };

    const handleCancel = () => {
        setInstance({ ...instance });
        setIsEditing(false);
    };

    const handleChange = (field: keyof UpstreamInstance, value: string | number | boolean) => {
        setInstance((prev) => ({
            ...prev,
            [field]: value,
        }));
    };

    const handleSave = async () => {
        const ok = await UpdateDestiantion(upstream_id, Instance);

        if (!ok) {
            console.log("Failed to update destination");
            return;
        }

        setIsEditing(false);
    };

    return (
        <li>
            {isEditing ? (
                <>
                    <input
                        value={Instance.url}
                        onChange={(e) => handleChange("url", e.target.value)}
                    />

                    <input
                        type="number"
                        value={Instance.weight}
                        onChange={(e) => handleChange("weight", Number(e.target.value))}
                    />

                    <label>
                        <input
                            type="checkbox"
                            checked={Instance.healthy}
                            onChange={(e) => handleChange("healthy", e.target.checked)}
                        />
                        Healthy
                    </label>

                    <input
                        value={Instance.health_check_route}
                        onChange={(e) => handleChange("health_check_route", e.target.value)}
                    />

                    <input
                        type="number"
                        value={Instance.health_check_interval}
                        onChange={(e) => handleChange("health_check_interval", Number(e.target.value))}
                    />

                    <button onClick={handleCancel}>Cancel</button>
                    <button onClick={handleSave}>Save</button>
                </>
            ) : (
                <>
                    <p onClick={handleEdit}>URL: {instance.url}</p>
                    <p onClick={handleEdit}>Weight: {instance.weight}</p>
                    <p onClick={handleEdit}>Healthy: {instance.healthy ? "Yes" : "No"}</p>
                    <p onClick={handleEdit}>Health Check Route: {instance.health_check_route}</p>
                    <p onClick={handleEdit}>Health Check Interval: {instance.health_check_interval}s</p>
                </>
            )}

            <button onClick={handleDelete}>Delete</button>
        </li>
    );
});

const RoutesTemplate = ({ upstream_id, route_ids }: { upstream_id: string, route_ids: string[] }) => {
  let [showmodal,setshow]=useState(false)
  useEffect(() => {
    
  },[])
  let handleAddDest = () => {
    console.log("asd")
    setshow(true)
  };
  return (
    <>
      <h3>ROUTES</h3>
      <button onClick={() => { handleAddDest() }}>Add Route</button>
      {showmodal ? <AddRouteModal upstream_id={ upstream_id } setshow={setshow} />:<></>}
      
        <ul>
            {route_ids.length > 0 ? (
                route_ids.map((route_id) => (
                  <RouteTemplate key={route_id} upstream_id={upstream_id} route_id={route_id}/>
                ))
            ) : (
                <p>No routes configured</p>
            )}
      </ul>
      </>
    );
};

const RouteTemplate = memo(({ upstream_id, route_id }: { upstream_id: string, route_id: string }) => {
    const [isEditing, setIsEditing] = useState(false);
    const [route, setRoute] = useState<Route | null>(null);

    const get_selected_upstream = useGlobalStore((state) => state.get_selected_upstream);
    const update_selected_store = useGlobalStore((state) => state.update_selected_store);

    useEffect(() => {
        const fetchRoute = async () => {
            const result = await GetRoute(route_id);

            if (!result) {
                console.log("Failed to fetch route");
                return;
            }

            setRoute(result);
        };

        fetchRoute();
    }, [route_id]);

    const handleEdit = () => {
        if (!route) return;
        setRoute({ ...route, methods: [...route.methods], opts: { ...route.opts } });
        setIsEditing(true);
    };

    const handleCancel = async () => {
        const result = await GetRoute(route_id);
        if (result) setRoute(result);
        setIsEditing(false);
    };

    const handleChange = (field: keyof Route, value: string | string[]) => {
        setRoute((prev) => prev ? { ...prev, [field]: value } : prev);
    };

    const handleDelete = async () => {
        const ok = await DeleteRoute(upstream_id, route_id);

        if (!ok) {
            console.log("Failed to delete route");
            return;
        }

        const upstream = get_selected_upstream();

        if (!upstream || upstream.id !== upstream_id) {
            console.log("No matching upstream selected");
            return;
        }

        update_selected_store({
            ...upstream,
            route_ids: upstream.route_ids.filter((id) => id !== route_id),
        });
    };

    const handleSave = async () => {
        if (!route) return;

        const upstream = get_selected_upstream();

        if (!upstream || upstream.id !== upstream_id) {
            console.log("No matching upstream selected");
            return;
        }

        const ok = await UpdateRoute(upstream_id, route);

        if (!ok) {
            console.log("Failed to update route");
            return;
        }

        setIsEditing(false);
    };

    if (!route) return <li>Loading route...</li>;

    return (
        <li>
            {isEditing ? (
                <>
                    <input
                        value={route.route_name}
                        placeholder="Route name"
                        onChange={(e) => handleChange("route_name", e.target.value)}
                    />

                    <input
                        value={route.path}
                        placeholder="Path"
                        onChange={(e) => handleChange("path", e.target.value)}
                    />

                    <label>Methods</label>
                    {["GET", "POST", "PUT", "PATCH", "DELETE"].map((method) => (
                        <label key={method}>
                            <input
                                type="checkbox"
                                checked={route.methods.includes(method)}
                                onChange={(e) => {
                                    const methods = e.target.checked
                                        ? [...route.methods, method]
                                        : route.methods.filter((item) => item !== method);
                                    handleChange("methods", methods);
                                }}
                            />
                            {method}
                        </label>
                    ))}

                    <h4>Matching</h4>
                    <select
                        value={route.opts.matching.type}
                        onChange={(e) =>
                            setRoute({
                                ...route,
                                opts: {
                                    ...route.opts,
                                    matching: { ...route.opts.matching, type: e.target.value },
                                },
                            })
                        }
                    >
                        <option value="exact">Exact</option>
                        {/*<option value="prefix">Prefix</option>
                        <option value="regex">Regex</option>*/}
                    </select>

                    <h4>Authentication</h4>
                    <label>
                        <input
                            type="checkbox"
                            checked={route.opts.authentication.enabled}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        authentication: {
                                            ...route.opts.authentication,
                                            enabled: e.target.checked,
                                        },
                                    },
                                })
                            }
                        />
                        Enabled
                    </label>

                    {route.opts.authentication.enabled && (
                        <>
                            <select
                                value={route.opts.authentication.type}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            authentication: {
                                                ...route.opts.authentication,
                                                type: e.target.value,
                                            },
                                        },
                                    })
                                }
                            >
                                <option value="api_key">API Key</option>
                                <option value="jwt">JWT</option>
                            </select>

                            <input
                                placeholder="Header"
                                value={route.opts.authentication.header}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            authentication: {
                                                ...route.opts.authentication,
                                                header: e.target.value,
                                            },
                                        },
                                    })
                                }
                            />

                            {route.opts.authentication.type === "api_key" && (
                                <input
                                    placeholder="API Key"
                                    value={route.opts.authentication.api_key_config?.key ?? ""}
                                    onChange={(e) =>
                                        setRoute({
                                            ...route,
                                            opts: {
                                                ...route.opts,
                                                authentication: {
                                                    ...route.opts.authentication,
                                                    api_key_config: { key: e.target.value },
                                                },
                                            },
                                        })
                                    }
                                />
                            )}

                            {route.opts.authentication.type === "jwt" && (
                                <input
                                    placeholder="JWT Key"
                                    value={route.opts.authentication.jwt_config?.key ?? ""}
                                    onChange={(e) =>
                                        setRoute({
                                            ...route,
                                            opts: {
                                                ...route.opts,
                                                authentication: {
                                                    ...route.opts.authentication,
                                                    jwt_config: { key: e.target.value },
                                                },
                                            },
                                        })
                                    }
                                />
                            )}
                        </>
                    )}

                    <h4>Rate Limiting</h4>
                    <label>
                        <input
                            type="checkbox"
                            checked={route.opts.rate_limit.enabled}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        rate_limit: {
                                            ...route.opts.rate_limit,
                                            enabled: e.target.checked,
                                        },
                                    },
                                })
                            }
                        />
                        Enabled
                    </label>

                    {route.opts.rate_limit.enabled && (
                        <>
                            <input
                                type="number"
                                value={route.opts.rate_limit.capacity}
                                placeholder="Capacity"
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            rate_limit: {
                                                ...route.opts.rate_limit,
                                                capacity: Number(e.target.value),
                                            },
                                        },
                                    })
                                }
                            />

                            <input
                                type="number"
                                value={route.opts.rate_limit.refill_rate}
                                placeholder="Refill rate"
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            rate_limit: {
                                                ...route.opts.rate_limit,
                                                refill_rate: Number(e.target.value),
                                            },
                                        },
                                    })
                                }
                            />

                            <input
                                value={route.opts.rate_limit.identifier}
                                placeholder="Identifier"
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            rate_limit: {
                                                ...route.opts.rate_limit,
                                                identifier: e.target.value,
                                            },
                                        },
                                    })
                                }
                            />
                        </>
                    )}

                    <h4>CORS</h4>
                    <label>
                        <input
                            type="checkbox"
                            checked={route.opts.cors.enabled}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        cors: {
                                            ...route.opts.cors,
                                            enabled: e.target.checked,
                                        },
                                    },
                                })
                            }
                        />
                        Enabled
                    </label>

                    {route.opts.cors.enabled && (
                        <>
                            <input
                                placeholder="Allowed origins (comma separated)"
                                value={route.opts.cors.allowed_origins.join(", ")}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            cors: {
                                                ...route.opts.cors,
                                                allowed_origins: e.target.value.split(",").map((v) => v.trim()),
                                            },
                                        },
                                    })
                                }
                            />

                            <input
                                placeholder="Allowed methods (comma separated)"
                                value={route.opts.cors.allowed_methods.join(", ")}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            cors: {
                                                ...route.opts.cors,
                                                allowed_methods: e.target.value.split(",").map((v) => v.trim()),
                                            },
                                        },
                                    })
                                }
                            />

                            <input
                                placeholder="Allowed headers (comma separated)"
                                value={route.opts.cors.allowed_headers.join(", ")}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            cors: {
                                                ...route.opts.cors,
                                                allowed_headers: e.target.value.split(",").map((v) => v.trim()),
                                            },
                                        },
                                    })
                                }
                            />

                            <label>
                                <input
                                    type="checkbox"
                                    checked={route.opts.cors.allow_credentials}
                                    onChange={(e) =>
                                        setRoute({
                                            ...route,
                                            opts: {
                                                ...route.opts,
                                                cors: {
                                                    ...route.opts.cors,
                                                    allow_credentials: e.target.checked,
                                                },
                                            },
                                        })
                                    }
                                />
                                Allow credentials
                            </label>
                        </>
                    )}

                    <button onClick={handleCancel}>Cancel</button>
                    <button onClick={handleSave}>Save</button>
                </>
            ) : (
                <>
                    <h3 onClick={handleEdit}>{route.route_name}</h3>
                    <p onClick={handleEdit}>Path: {route.path}</p>
                    <p onClick={handleEdit}>Methods: {route.methods.join(", ")}</p>
                    <p onClick={handleEdit}>Matching: {route.opts.matching.type}</p>
                    <p onClick={handleEdit}>Authentication: {route.opts.authentication.enabled ? route.opts.authentication.type : "Disabled"}</p>
                    <p onClick={handleEdit}>Rate Limiting: {route.opts.rate_limit.enabled ? "Enabled" : "Disabled"}</p>
                    <p onClick={handleEdit}>CORS: {route.opts.cors.enabled ? "Enabled" : "Disabled"}</p>
                </>
            )}

            <button onClick={handleDelete}>Delete</button>
        </li>
    );
});

const AddRouteModal = ({ upstream_id, setshow }: { upstream_id: string, setshow: React.Dispatch<React.SetStateAction<boolean>> }) => {
  let get_selected_upstream = useGlobalStore(
    (state) => state.get_selected_upstream,
  );
  let update_selected_store = useGlobalStore(
    (state) => state.update_selected_store,
  );
    const [route, setRoute] = useState<Route>({
        route_id: "",
        upstream_id,
        route_name: "",
        path: "",
        methods: ["GET"],
        opts: {
            matching: {
                type: "exact",
            },
            authentication: {
                enabled: false,
                type: "api_key",
                header: "Authorization",
                api_key_config: {
                    key: "",
                },
            },
            rate_limit: {
                enabled: false,
                capacity: 100,
                refill_rate: 10,
                identifier: "ip",
            },
            cors: {
                enabled: false,
                allowed_origins: [],
                allowed_methods: ["GET"],
                allowed_headers: ["Content-Type", "Authorization"],
                allow_credentials: false,
            },
        },
    });

    const [origins, setOrigins] = useState("");
    const [allowedHeaders, setAllowedHeaders] = useState("Content-Type, Authorization");

    const handleSubmit = async () => {
        if (!route.route_name.trim() || !route.path.trim() || route.methods.length === 0) {
            console.log("Please fill all required fields");
            return;
        }

        const newRoute = {
            ...route,
            upstream_id,
            opts: {
                ...route.opts,
                cors: {
                    ...route.opts.cors,
                    allowed_origins: origins.split(",").map((item) => item.trim()).filter(Boolean),
                    allowed_headers: allowedHeaders.split(",").map((item) => item.trim()).filter(Boolean),
                },
            },
        };

        // Call your AddRoute API helper here.
      const result = await AddRoute(upstream_id, newRoute);

      if (!result) {
          console.log("Failed to add route");
          return;
      }

      const upstream = get_selected_upstream();
      
      if (!upstream || upstream.id !== upstream_id) {
          console.log("No matching upstream selected");
          return;
      }
      
      update_selected_store({
          ...upstream,
          route_ids: [...upstream.route_ids, result],
      });

      setshow(false);
    };

    const toggleMethod = (method: string) => {
        setRoute((prev) => ({
            ...prev,
            methods: prev.methods.includes(method)
                ? prev.methods.filter((item) => item !== method)
                : [...prev.methods, method],
        }));
    };

    return (
        <div className="modal-overlay">
            <div className="modal">
                <h2>Add Route</h2>

                <h3>Basic Configuration</h3>

                <input
                    placeholder="Route name"
                    value={route.route_name}
                    onChange={(e) => setRoute({ ...route, route_name: e.target.value })}
                />

                <input
                    placeholder="Path (e.g. /users)"
                    value={route.path}
                    onChange={(e) => setRoute({ ...route, path: e.target.value })}
                />

                <label>HTTP Methods</label>
                <div>
                    {["GET", "POST", "PUT", "PATCH", "DELETE"].map((method) => (
                        <label key={method}>
                            <input
                                type="checkbox"
                                checked={route.methods.includes(method)}
                                onChange={() => toggleMethod(method)}
                            />
                            {method}
                        </label>
                    ))}
                </div>

                <h3>Matching</h3>

                <select
                    value={route.opts.matching.type}
                    onChange={(e) =>
                        setRoute({
                            ...route,
                            opts: {
                                ...route.opts,
                                matching: { type: e.target.value },
                            },
                        })
                    }
                >
                    <option value="exact">Exact</option>
                    {/*<option value="prefix">Prefix</option>
                    <option value="regex">Regex</option>*/}
                </select>

                <h3>Authentication</h3>

                <label>
                    <input
                        type="checkbox"
                        checked={route.opts.authentication.enabled}
                        onChange={(e) =>
                            setRoute({
                                ...route,
                                opts: {
                                    ...route.opts,
                                    authentication: {
                                        ...route.opts.authentication,
                                        enabled: e.target.checked,
                                    },
                                },
                            })
                        }
                    />
                    Enable Authentication
                </label>

                {route.opts.authentication.enabled && (
                    <>
                        <select
                            value={route.opts.authentication.type}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        authentication: {
                                            ...route.opts.authentication,
                                            type: e.target.value,
                                        },
                                    },
                                })
                            }
                        >
                            <option value="api_key">API Key</option>
                            <option value="jwt">JWT</option>
                        </select>

                        <input
                            placeholder="Authentication header"
                            value={route.opts.authentication.header}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        authentication: {
                                            ...route.opts.authentication,
                                            header: e.target.value,
                                        },
                                    },
                                })
                            }
                        />

                        {route.opts.authentication.type === "api_key" && (
                            <input
                                placeholder="API Key"
                                value={route.opts.authentication.api_key_config?.key ?? ""}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            authentication: {
                                                ...route.opts.authentication,
                                                api_key_config: { key: e.target.value },
                                            },
                                        },
                                    })
                                }
                            />
                        )}

                        {route.opts.authentication.type === "jwt" && (
                            <input
                                placeholder="JWT Key"
                                value={route.opts.authentication.jwt_config?.key ?? ""}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            authentication: {
                                                ...route.opts.authentication,
                                                jwt_config: { key: e.target.value },
                                            },
                                        },
                                    })
                                }
                            />
                        )}
                    </>
                )}

                <h3>Rate Limiting</h3>

                <label>
                    <input
                        type="checkbox"
                        checked={route.opts.rate_limit.enabled}
                        onChange={(e) =>
                            setRoute({
                                ...route,
                                opts: {
                                    ...route.opts,
                                    rate_limit: {
                                        ...route.opts.rate_limit,
                                        enabled: e.target.checked,
                                    },
                                },
                            })
                        }
                    />
                    Enable Rate Limiting
                </label>

                {route.opts.rate_limit.enabled && (
                    <>
                        <input
                            type="number"
                            placeholder="Capacity"
                            value={route.opts.rate_limit.capacity}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        rate_limit: {
                                            ...route.opts.rate_limit,
                                            capacity: Number(e.target.value),
                                        },
                                    },
                                })
                            }
                        />

                        <input
                            type="number"
                            placeholder="Refill Rate"
                            value={route.opts.rate_limit.refill_rate}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        rate_limit: {
                                            ...route.opts.rate_limit,
                                            refill_rate: Number(e.target.value),
                                        },
                                    },
                                })
                            }
                        />

                        <input
                            placeholder="Identifier (ip, user, etc.)"
                            value={route.opts.rate_limit.identifier}
                            onChange={(e) =>
                                setRoute({
                                    ...route,
                                    opts: {
                                        ...route.opts,
                                        rate_limit: {
                                            ...route.opts.rate_limit,
                                            identifier: e.target.value,
                                        },
                                    },
                                })
                            }
                        />
                    </>
                )}

                <h3>CORS</h3>

                <label>
                    <input
                        type="checkbox"
                        checked={route.opts.cors.enabled}
                        onChange={(e) =>
                            setRoute({
                                ...route,
                                opts: {
                                    ...route.opts,
                                    cors: {
                                        ...route.opts.cors,
                                        enabled: e.target.checked,
                                    },
                                },
                            })
                        }
                    />
                    Enable CORS
                </label>

                {route.opts.cors.enabled && (
                    <>
                        <input
                            placeholder="Allowed origins (comma separated)"
                            value={origins}
                            onChange={(e) => setOrigins(e.target.value)}
                        />

                        <input
                            placeholder="Allowed headers (comma separated)"
                            value={allowedHeaders}
                            onChange={(e) => setAllowedHeaders(e.target.value)}
                        />

                        <label>
                            <input
                                type="checkbox"
                                checked={route.opts.cors.allow_credentials}
                                onChange={(e) =>
                                    setRoute({
                                        ...route,
                                        opts: {
                                            ...route.opts,
                                            cors: {
                                                ...route.opts.cors,
                                                allow_credentials: e.target.checked,
                                            },
                                        },
                                    })
                                }
                            />
                            Allow Credentials
                        </label>
                    </>
                )}

                <button onClick={() => setshow(false)}>Cancel</button>
                <button onClick={handleSubmit}>Add Route</button>
            </div>
        </div>
    );
};
