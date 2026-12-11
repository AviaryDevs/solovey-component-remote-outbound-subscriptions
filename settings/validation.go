//go:build !minimal

package settings

import (
	"fmt"
	"slices"

	subconversion "github.com/AviaryDevs/solovey-host/subscriptions/conversion"
)

var groupAdaptations = [...]string{"urltest", "selector", "failover"}

// GroupAdaptations returns the choices accepted by the feature.
func GroupAdaptations() []string {
	return slices.Clone(groupAdaptations[:])
}

// Validate keeps the accepted conversion policy and group options consistent with the settings UI.
func Validate(key string, value string, _ string) error {
	switch key {
	case GroupAdaptationKey:
		if !slices.Contains(groupAdaptations[:], value) {
			return fmt.Errorf("invalid remote outbound group adaptation setting:  %s", key)
		}
	case ConversionPolicyKey:
		if err := subconversion.ValidatePolicyJSON(value); err != nil {
			return fmt.Errorf("invalid remote outbound conversion policy setting:  %v", err)
		}
	}
	return nil
}
