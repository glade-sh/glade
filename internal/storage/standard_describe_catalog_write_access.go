package storage

import (
	"encoding/json"
	"strings"
	"sync"
)

// StandardObjectWriteAccess holds the object-level write capabilities from the
// standard describe catalog.
type StandardObjectWriteAccess struct {
	Createable bool
	Updateable bool
	Deletable  bool
}

var standardObjectWriteAccessCache sync.Map

// StandardObjectDescribeWriteAccess returns standard describe write capabilities.
// An uncaptured facet leaves the running user's ordinary permission checks in
// effect. The pack retains these flags independently of the full schema decoder.
func StandardObjectDescribeWriteAccess(objectName string) StandardObjectWriteAccess {
	key := standardObjectLookupKey(objectName)
	if cached, ok := standardObjectWriteAccessCache.Load(key); ok {
		return cached.(StandardObjectWriteAccess)
	}
	fallback := StandardObjectWriteAccess{Createable: true, Updateable: true, Deletable: true}
	entry, ok := lookupStandardDescribeCatalogV2Index(standardDescribeCatalogV2Index, objectName)
	if !ok {
		if strings.HasSuffix(key, "feed") {
			if stub, exists := standardSObjectStubPackMemberForName(objectName); exists {
				// Record feeds are views of FeedItem. A stub-only view
				// cannot insert a post through its own object type.
				if _, view := StandardRecordFeedParent(objectName, stub.Fields["ParentId"]); view {
					fallback.Createable = false
					standardObjectWriteAccessCache.Store(key, fallback)
				}
			}
		}
		return fallback
	}
	var captured struct {
		Createable *bool `json:"createable"`
		Updateable *bool `json:"updateable"`
		Deletable  *bool `json:"deletable"`
	}
	access := fallback
	if err := withStandardDescribeCatalogV2MemberBytes(standardDescribeCatalogV2Pack, entry,
		standardDescribeCatalogV2Magic, len(standardDescribeCatalogV2Index), func(data []byte) error {
			return json.Unmarshal(data, &captured)
		}); err == nil {
		access = StandardObjectWriteAccess{
			Createable: FieldFlagValue(captured.Createable, true),
			Updateable: FieldFlagValue(captured.Updateable, true),
			Deletable:  FieldFlagValue(captured.Deletable, true),
		}
	}
	standardObjectWriteAccessCache.Store(key, access)
	return access
}

// StandardRecordFeedParent identifies the source parent type of a custom
// object's __Feed type, or of a standard
// record feed from its schema. FeedItem supplies the record data for the view.
func StandardRecordFeedParent(objectName string, parent Field) (string, bool) {
	if len(parent.ReferenceTo) != 1 {
		return "", false
	}
	if base, custom := strings.CutSuffix(parent.ReferenceTo[0], "__c"); custom {
		if !strings.EqualFold(objectName, base+"__Feed") {
			return "", false
		}
	} else if !strings.EqualFold(objectName, parent.ReferenceTo[0]+"Feed") || !IsKnownStandardObject(objectName) {
		return "", false
	}
	return parent.ReferenceTo[0], true
}
