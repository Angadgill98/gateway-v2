import React, { memo, useState } from "react";
import { useGlobalStore } from "../../store/global";
import { AddDestination, ChangeStartegy, DeleteDestination, UpdateDestiantion } from "./Upstream";
import type { LoadBalancingOptions, UpstreamInstance } from "../../Api/models";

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

          <InstancesTempalte upstream_id={upstream.id} destinations={upstream.destinations}/>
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

const InstancesTempalte = memo(({ upstream_id, destinations }: {upstream_id: string;destinations: UpstreamInstance[]}) => {
  let [showmodal,setshow]=useState(false)

  let handleAddDest = () => {
    console.log("asd")
    setshow(true)
  };
  return (
    <>
      <button onClick={() => { handleAddDest() }}>Add destination</button>
      {showmodal ? <AddDestinationModal upstream_id={ upstream_id } setshow={setshow} />:<></>}
      <ul>
        {destinations.length > 0 ?
          destinations.map((dest) => (
            <DestinationTemplate key={dest.id} upstream_id={upstream_id} destination={dest}/>            
          ))
          : <p>No destinations</p>
        }
      </ul>
      
    </>
  );
});

const AddDestinationModal = ({ upstream_id,setshow }: { upstream_id: string,setshow: React.Dispatch<React.SetStateAction<boolean>>}) => {
  let [instance, setInstance] = useState<UpstreamInstance>({
    id:"tempid",
    url: "",
    weight: 1,
    healthy: true,
    health_check_route: "",
    health_check_interval: 30,
  });
  let update_selected_store = useGlobalStore(
    (state) => state.update_selected_store,
  );
  let get_selected_upstream = useGlobalStore(
    (state) => state.get_selected_upstream,
  );

  
  let handleSubmit = async () => {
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

    let upstream = get_selected_upstream();
    if (upstream === null) {
      console.log("No upstream selected");
      return;
    }
    update_selected_store({
      ...upstream,
      destinations: [...upstream.destinations, result],
    });

    setshow(false);
    console.log("Destination added:", result);
  };
  
  return (
    <div className="modal-overlay">
      <div className="modal">
        <h2>Add destination</h2>

        <input
          placeholder="Destination URL"
          value={instance.url}
          onChange={(e) => setInstance({ ...instance, url: e.target.value })}
        />

        <input
          type="number"
          placeholder="Weight"
          value={instance.weight}
          onChange={(e) =>
            setInstance({ ...instance, weight: Number(e.target.value) })
          }
        />

        <input
          placeholder="Health check route"
          value={instance.health_check_route}
          onChange={(e) =>
            setInstance({ ...instance, health_check_route: e.target.value })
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
            checked={instance.healthy}
            onChange={(e) =>
              setInstance({ ...instance, healthy: e.target.checked })
            }
          />
          Healthy
        </label>

        <button onClick={handleSubmit}>Add</button>
      </div>
    </div>
  );
};

const DestinationTemplate = memo(({ upstream_id, destination }: { upstream_id: string, destination: UpstreamInstance }) => {
    const [isEditing, setIsEditing] = useState(false);
    const [instance, setInstance] = useState<UpstreamInstance>(destination);

    let get_selected_upstream = useGlobalStore(
      (state) => state.get_selected_upstream,
    );
    let update_selected_store = useGlobalStore(
      (state) => state.update_selected_store,
    );

    let handle_delete = async () => {
      let ok = await DeleteDestination(upstream_id, destination.id);

      if (!ok) {
        console.log("Failed to delete destination");
        return;
      }

      let upstream = get_selected_upstream();

      if (!upstream || upstream.id !== upstream_id) {
        console.log("No matching upstream selected");
        return;
      }

      update_selected_store({
        ...upstream,
        destinations: upstream.destinations.filter(
          (item) => item.id !== destination.id,
        ),
      });
    };

    const handleEdit = () => {
        setInstance({ ...destination });
        setIsEditing(true);
    };
    
    const handleCancel = () => {
        setInstance({ ...destination });
        setIsEditing(false);
    };
  
    const handleChange = (field: keyof UpstreamInstance,value: string | number | boolean,) => {
      setInstance((prev) => ({
        ...prev,
        [field]: value,
      }));
    };
  
    const handleSave = async () => {
        const upstream = get_selected_upstream();
    
        if (!upstream || upstream.id !== upstream_id) {
            console.log("No matching upstream selected");
            return;
        }
    
        const ok = await UpdateDestiantion(upstream_id, instance);
    
        if (!ok) {
            console.log("Failed to update destination");
            return;
        }
    
        update_selected_store({
            ...upstream,
            destinations: upstream.destinations.map((item) =>
                item.id === destination.id ? { ...instance } : item
            ),
        });
    
        setIsEditing(false);
    };

    return (
        <li>
            {isEditing ? (
                <>
                    <input value={instance.url} onChange={(e) => handleChange("url", e.target.value)} />
                    <input type="number" value={instance.weight} onChange={(e) => handleChange("weight", Number(e.target.value))} />
                    <label>
                        <input type="checkbox" checked={instance.healthy} onChange={(e) => handleChange("healthy", e.target.checked)} />
                        Healthy
                    </label>
                    <input value={instance.health_check_route} onChange={(e) => handleChange("health_check_route", e.target.value)} />
                    <input type="number" value={instance.health_check_interval} onChange={(e) => handleChange("health_check_interval", Number(e.target.value))} />
                    <button onClick={handleCancel}>Cancel</button>
                    <button onClick={handleSave}>Save</button>
                </>
            ) : (
                <>
                    <p onClick={handleEdit}>URL: {destination.url}</p>
                    <p onClick={handleEdit}>Weight: {destination.weight}</p>
                    <p onClick={handleEdit}>Healthy: {destination.healthy ? "Yes" : "No"}</p>
                    <p onClick={handleEdit}>Health Check Route: {destination.health_check_route}</p>
                    <p onClick={handleEdit}>Health Check Interval: {destination.health_check_interval}s</p>
                </>
            )}

            <button onClick={handle_delete}>Delete</button>
        </li>
    );
});