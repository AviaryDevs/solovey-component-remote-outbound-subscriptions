//go:build !minimal

package remote

// MetadataTargets indexes the outbounds participating in a metadata projection.
// Row lookup prefers a matching nonzero ID and falls back to the observed tag.
type MetadataTargets struct {
	IDs   []uint
	Tags  []string
	byID  map[uint]map[string]any
	byTag map[string]map[string]any
}

func IndexOutboundMetadata(outbounds []map[string]any) MetadataTargets {
	ids := make([]uint, 0, len(outbounds))
	tags := make([]string, 0, len(outbounds))
	byID := map[uint]map[string]interface{}{}
	byTag := map[string]map[string]interface{}{}
	for index := range outbounds {
		id := uintFromInterface(outbounds[index]["id"])
		tag, _ := outbounds[index]["tag"].(string)
		if id != 0 {
			ids = append(ids, id)
			byID[id] = outbounds[index]
		}
		if tag != "" {
			tags = append(tags, tag)
			byTag[tag] = outbounds[index]
		}
	}
	return MetadataTargets{IDs: ids, Tags: tags, byID: byID, byTag: byTag}
}

func (targets MetadataTargets) target(id uint, tag string) map[string]any {
	if match := targets.byID[id]; match != nil {
		return match
	}
	return targets.byTag[tag]
}

func (targets MetadataTargets) AnnotateMissing(id uint, tag, source, reason string) {
	target := targets.target(id, tag)
	if target == nil {
		return
	}
	appendComponentBadge(target, map[string]string{
		"labelKey": "remoteOutbound.missing", "color": "warning", "variant": "warning", "vuetifyVariant": "flat",
	})
	target["componentNotice"] = firstNonEmpty(source, reason)
}

func (targets MetadataTargets) AnnotateManaged(id uint, tag, group string) {
	target := targets.target(id, tag)
	if target == nil {
		return
	}
	appendComponentBadge(target, map[string]string{
		"labelKey": "remoteOutbound.managedOutbound", "color": "info", "variant": "secondary", "vuetifyVariant": "tonal",
	})
	target["componentDeleteHintKey"] = "remoteOutbound.deleteManagedOutboundWarning"
	if group != "" {
		target["remoteOutboundGroups"] = appendUniqueStringInterface(target["remoteOutboundGroups"], group)
	}
}

func uintFromInterface(value interface{}) uint {
	switch v := value.(type) {
	case uint:
		return v
	case int:
		if v > 0 {
			return uint(v)
		}
	case int64:
		if v > 0 {
			return uint(v)
		}
	case float64:
		if v > 0 {
			return uint(v)
		}
	}
	return 0
}

func appendComponentBadge(target map[string]interface{}, badge map[string]string) {
	if target == nil {
		return
	}
	existing, _ := target["componentBadges"].([]map[string]string)
	for _, item := range existing {
		if item["labelKey"] == badge["labelKey"] && item["label"] == badge["label"] {
			return
		}
	}
	target["componentBadges"] = append(existing, badge)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func appendUniqueStringInterface(value interface{}, next string) []string {
	existing, _ := value.([]string)
	for _, item := range existing {
		if item == next {
			return existing
		}
	}
	return append(existing, next)
}
