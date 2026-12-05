package resolution

import (
	"fmt"

	"load-balancer/internal/experiment/scenario/models"
	"load-balancer/internal/experiment/scenario/validators"
)

// Every state resolves independently. RX retains the configured ingress stage;
// TX adds physical serialization and an aggregate queue, with no travel or loss.
func normalizeInterfaces(
	lb models.LoadBalancerStateConfig,
	fixed models.FixedConfig,
	path string,
) (*models.NormalizedInterfacesConfig, error) {
	if fixed.LoadBalancer.InterfaceProfile != "separate" {
		if lb.Interfaces != nil && *lb.Interfaces != (models.InterfacesConfig{}) {
			return nil, fmt.Errorf("%s: requires the separate interface profile", path)
		}
		return nil, nil
	}
	patch := models.InterfacesConfig{}
	if lb.Interfaces != nil {
		patch = *lb.Interfaces
	}
	defaults := fixed.Network.Defaults
	tx := models.LinkConfig{
		BandwidthBitsPerSecond:      defaults.BandwidthBitsPerSecond,
		QueueCapacity:               defaults.QueueCapacity,
		QueuePolicy:                 defaults.QueuePolicy,
		CongestionSojournThreshold:  defaults.CongestionSojournThreshold,
		CongestionThresholdPercent:  defaults.CongestionThresholdPercent,
		CongestionSignalProbability: defaults.CongestionSignalProbability,
	}
	result := models.NormalizedInterfacesConfig{}
	for _, entry := range []struct {
		name   string
		patch  models.InterfaceConfig
		target *models.NormalizedInterfaceConfig
	}{
		{"client", patch.Client, &result.Client},
		{"backend", patch.Backend, &result.Backend},
	} {
		var err error
		entry.target.RX, err = applyInterfacePatch(lb.Ingress, entry.patch.RX, path+"."+entry.name+".rx")
		if err != nil {
			return nil, err
		}
		entry.target.TX, err = applyInterfacePatch(tx, entry.patch.TX, path+"."+entry.name+".tx")
		if err != nil {
			return nil, err
		}
	}
	return &result, nil
}

func applyInterfacePatch(base models.LinkConfig, patch models.InterfaceResourcePatch, path string) (models.LinkConfig, error) {
	if patch.BandwidthBitsPerSecond != nil {
		base.BandwidthBitsPerSecond = *patch.BandwidthBitsPerSecond
	}
	if patch.QueueCapacity != nil {
		base.QueueCapacity = *patch.QueueCapacity
	}
	if err := validators.ValidateLink(base, path); err != nil {
		return models.LinkConfig{}, err
	}
	return base, nil
}
