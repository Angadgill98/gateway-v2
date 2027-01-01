package eventmanager

import (
	"context"
	"engine/engine/repo"
	"engine/models"
)










func (e *EventManager) CreateDestination(instance_id string) {
	upstream_instance, err := repo.GLOBAL_DB.DestinationRepo.GetDestinationByID(context.Background(), instance_id)
	if err != nil {
		return
	}
	
	////////////just for the destaitnion manager//////////////
	strat_info, err := e.DestinationManager.GetStartInfo(upstream_instance.UpstreamID)

	if err != nil {
		loadBalancingOpts, err := repo.GLOBAL_DB.UpstreamRepo.GetLoadBalancingOptionsByID(context.Background(), upstream_instance.UpstreamID)
		if err != nil {
			return
		}

		err = e.DestinationManager.SetStartInfo(upstream_instance.UpstreamID, loadBalancingOpts.Algorithm, []*models.UpstreamInstance{upstream_instance})
		if err != nil {
			return
		}

		return
	}

	err = strat_info.Strategy.AddDestination(upstream_instance.UpstreamID, upstream_instance.Weight)
	if err != nil {
		return
	}

	////////////just for the health manager//////////////
	e.HealthManager.AddDestination(upstream_instance.UpstreamID,upstream_instance)


	////////////for the proxy manager we use lazy loading so nothing here//////////////
	
	
}

func (e *EventManager) DeleteDestination(upstream_id string,instance_id string) {
	////////////just for the destaitnion manager//////////////
	strat_info, err := e.DestinationManager.GetStartInfo(upstream_id)

	if err != nil {
		return
	}

	err = strat_info.Strategy.RemoveDestination(instance_id)
	if err != nil {
		return
	}

	////////////just for the health manager//////////////
	e.HealthManager.RemoveDestination(upstream_id,instance_id)

	////////////for the proxy manager//////////////
	e.ProxyManager.RemoveReverseProxy(instance_id)
}

func (e *EventManager) UpdateDestination(old*models.UpstreamInstance,new *models.UpstreamInstance) {

    // if old.URL != new.URL {
    //     e.ProxyManager.UpdateReverseProxy(new.ID, new)
    // }

    // if old.Weight != new.Weight {
    //     e.DestinationManager.UpdateWeight(new.UpstreamID, new.ID, new.Weight)
    // }

    // if old.Active != new.Active {
    //     // Handle activation/deactivation in DestinationManager.
    // }

    // if old.HealthCheckRoute != new.HealthCheckRoute ||
    //     old.HealthCheckInterval != new.HealthCheckInterval {
    //     StartHealthCheck(new.UpstreamID, new)
    // }
}