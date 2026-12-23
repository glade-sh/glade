package storage

import (
	"crypto/sha256"
	"maps"
	"reflect"
	"testing"
)

// The digest is the serialized result on the release main at 0574a2848cf9, plus the
// native relationship orders of relationship_order_standard/org.tsv and the
// captured MessagingSession.CampaignId supplement
// (messaging_campaign_presence/facets.tsv), the captured describe facets of
// the messaging required fields and PermissionsFieldServiceAccess on Profile
// and PermissionSet (see plain_developer_spread_neighbor_test.go).
// This uncaptured shape exercises lazy installs followed by a completed spread.
// The pin also includes the catalog's Name.Type Knowledge__ka and Knowledge__kav
// entries (knowledge_entity_picklists/catalog-baseline.tsv, restored by
// scripts/remove-custom-entity-picklist-values.py). That is the only object
// that differs from the previous pin: the stored catalog keeps the entries and
// the REST and Apex routes project them per shape (REST lists them only in the
// Knowledge-enabled shape, native rows in knowledge_entity_picklist_rest/org.tsv;
// anonymous Apex omits them in every shape). The two entries carry the
// catalogSynthesized provenance marker, which separates them from entries an
// org stores.
func TestSpreadReleaseNeighborDigest(t *testing.T) {
	was := SetStandardCatalogReleaseEnabled(true)
	defer SetStandardCatalogReleaseEnabled(was)
	org := sourceSpreadLazyOrg([]string{"MultiCurrency"})
	for _, name := range []string{"Account", "Contact", "Opportunity"} {
		EnsureStandardObject(&org, name)
	}
	MaterializeStandardObjectSpread(&org)
	// The pin predates the currency facets captured in the embedded describe.
	// TestOpportunityLineItemPriceScaleNativeConformance checks the resulting
	// price reads at APIs 50–68. Compare the six new values directly, then
	// compare every other byte against the original pin.
	item := org.Objects["OpportunityLineItem"]
	item.Definition.Fields = maps.Clone(item.Definition.Fields)
	for _, name := range []string{"UnitPrice", "TotalPrice"} {
		field := item.Definition.Fields[name]
		if field.Precision != 18 || field.Scale != 2 || !field.ScaleSpecified {
			t.Fatalf("OpportunityLineItem.%s precision=%d scale=%d specified=%t", name, field.Precision, field.Scale, field.ScaleSpecified)
		}
		field.Precision, field.Scale, field.ScaleSpecified = 0, 0, false
		item.Definition.Fields[name] = field
	}
	org.Objects["OpportunityLineItem"] = item
	// The complete pin adds the five stored finance fields and the currency
	// facets checked against the API 67.0 PU describe. The stored USD choice
	// carries its generated provenance so record reads can defer to the DML default.
	const completeSHA = "b93fbbe494e3bb4ce4b3869bd0d14335979f05d762e80124046d1326ea526c9c"
	data, err := marshalHistoricalSpreadBaseline(t, org, completeSHA)
	if err != nil {
		t.Fatal(err)
	}
	if got := sha256.Sum256(data); got != [32]byte{0x90, 0xf8, 0x33, 0x94, 0xa2, 0x1d, 0x07, 0xfd, 0xda, 0xc5, 0xb3, 0x74, 0xdc, 0x21, 0x1b, 0xf1, 0x3b, 0x07, 0x5c, 0x2d, 0xd4, 0x12, 0x15, 0x37, 0x85, 0xe5, 0xf5, 0x08, 0x2c, 0x0b, 0x77, 0xd6} {
		t.Fatalf("serialized neighbor differs from the release baseline: %x", got)
	}
}

func TestSpreadTemplateOrgIdentityForSafeCells(t *testing.T) {
	for _, phase := range []string{standardSpreadPlain, standardSpreadShaped} {
		checked := 0
		for _, name := range KnownStandardObjectNames() {
			first := NewOrgState()
			first.OrgID = "first"
			first.EnableStandardSpreadSource()
			first.StandardSpread = phase
			second := NewOrgState()
			second.OrgID = "second"
			second.EnableStandardSpreadSource()
			second.StandardSpread = phase
			if _, owed := spreadObjectOwed(&first, name); !owed {
				continue
			}
			spreadTemplates.Clear()
			a, aok := spreadTemplate(&first, name)
			spreadTemplates.Clear()
			b, bok := spreadTemplate(&second, name)
			if aok != bok || !reflect.DeepEqual(a, b) {
				t.Fatalf("%s %s differs across identities", phase, name)
			}
			if aok {
				checked++
			}
			if checked == 2 {
				break
			}
		}
		spreadTemplates.Clear()
		if checked != 2 {
			t.Fatalf("%s: only %d safe cells", phase, checked)
		}
	}
}

// A never-dropped in-flight cell keeps the original nonblocking answer. The
// reset matters: an earlier test's release may have dropped this plain key,
// and a dropped key waits for its rebuild instead.
func TestSpreadObjectUntouchedPendingNeighbor(t *testing.T) {
	resetSpreadMemos(t)
	plain := NewOrgState()
	plain.OrgID = DefaultOrgID
	plain.EnableStandardSpreadSource()
	name := ""
	for _, candidate := range KnownStandardObjectNames() {
		if _, owed := spreadObjectOwed(&plain, candidate); owed {
			name = candidate
			break
		}
	}
	if name == "" {
		t.Fatal("no owed object")
	}
	if _, ok := installSpreadObject(&plain, name); !ok {
		t.Fatal("plain install failed")
	}
	_, hasRecordType := plain.Objects["RecordType"]
	key := spreadTemplateKey{phase: plain.StandardSpread, signature: canonicalFeatureSignature(plain.Features), multiCurr: plain.HasFeature("MultiCurrency"), recordType: hasRecordType, object: name}
	old, loaded := spreadTemplates.Load(key)
	if !loaded {
		t.Fatal("installed template missing")
	}
	spreadTemplates.Store(key, &spreadTemplateCell{})
	defer spreadTemplates.Store(key, old)
	if plain.SpreadObjectUntouched(name) {
		t.Fatal("pending template reported untouched")
	}
}
