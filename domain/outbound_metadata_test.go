//go:build !minimal

package remote

import (
	"reflect"
	"testing"
)

func TestManagedOutboundMetadataPrefersIDAndDeduplicatesGroups(t *testing.T) {
	byID := map[string]any{"id": float64(7), "tag": "renamed"}
	byTag := map[string]any{"id": uint(11), "tag": "old"}
	targets := IndexOutboundMetadata([]map[string]any{byID, byTag})
	if !reflect.DeepEqual(targets.IDs, []uint{7, 11}) || !reflect.DeepEqual(targets.Tags, []string{"renamed", "old"}) {
		t.Fatal("outbound lookup keys changed")
	}
	targets.AnnotateMissing(7, "old", "source", "reason")
	targets.AnnotateManaged(7, "old", "first")
	targets.AnnotateManaged(7, "old", "first")
	targets.AnnotateManaged(7, "old", "second")
	targets.AnnotateManaged(7, "old", "")
	targets.AnnotateMissing(0, "unmatched", "ignored", "ignored")
	if got := byID["componentBadges"].([]map[string]string); len(got) != 2 || got[0]["labelKey"] != "remoteOutbound.missing" || got[1]["labelKey"] != "remoteOutbound.managedOutbound" {
		t.Fatalf("wrong badges: %v", got)
	}
	if got := byID["remoteOutboundGroups"]; !reflect.DeepEqual(got, []string{"first", "second"}) || byID["componentNotice"] != "source" || byID["componentDeleteHintKey"] != "remoteOutbound.deleteManagedOutboundWarning" || len(byTag) != 2 {
		t.Fatal("metadata or ID priority changed")
	}
	targets.AnnotateMissing(99, "old", "", "fallback")
	targets.AnnotateManaged(0, "old", "fallback group")
	if byTag["componentNotice"] != "fallback" || !reflect.DeepEqual(byTag["remoteOutboundGroups"], []string{"fallback group"}) {
		t.Fatal("tag or reason fallback was lost")
	}
}
