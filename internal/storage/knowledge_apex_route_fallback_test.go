package storage

import "testing"

// The Knowledge packet contains REST describe and REST SOQL only. It must not
// populate the Apex field-version policy, which had no Knowledge rows on main.
func TestKnowledgeRESTEvidenceDoesNotChangeApexFieldVersions(t *testing.T) {
	for _, row := range []struct{ object, field string }{
		{"Knowledge__kav", "NextReviewDate"},
		{"Knowledge__kav", "LargeLanguageModel"},
		{"KnowledgeArticleVersion", "NextReviewDate"},
		{"KnowledgeArticleVersion", "LargeLanguageModel"},
		{"KnowledgeArticle", "IsGeneratedByLlm"},
	} {
		for _, api := range []string{"50.0", "57.0", "58.0", "59.0", "62.0", "68.0"} {
			t.Run(row.object+"."+row.field+"@"+api, func(t *testing.T) {
				if visible, captured := StandardFeatureFieldVersion(row.object, row.field, api); captured {
					t.Fatalf("REST-only evidence changed Apex field version: visible=%v", visible)
				}
			})
		}
	}
}

// The larger feature-field capture also used REST describe only. Main had no
// Apex field-version entry for these independently versioned Account fields.
func TestRESTFeatureEvidenceDoesNotChangeApexFieldVersions(t *testing.T) {
	for _, field := range []string{"ActionVisibilityId", "EffectiveDate"} {
		for _, api := range []string{"50.0", "51.0", "55.0", "56.0", "67.0", "68.0"} {
			t.Run(field+"@"+api, func(t *testing.T) {
				if visible, captured := StandardFeatureFieldVersion("Account", field, api); captured {
					t.Fatalf("REST-only evidence changed Apex field version: visible=%v", visible)
				}
			})
		}
	}
}

func TestRESTFieldVersionKeepsRESTEvidence(t *testing.T) {
	for _, row := range []struct {
		object, field, api string
		visible            bool
	}{
		{"Knowledge__kav", "NextReviewDate", "57.0", false},
		{"Knowledge__kav", "NextReviewDate", "58.0", true},
		{"Knowledge__kav", "LargeLanguageModel", "58.0", false},
		{"Knowledge__kav", "LargeLanguageModel", "59.0", true},
	} {
		visible, captured := StandardRESTFieldVersion(row.object, row.field, row.api)
		if !captured || visible != row.visible {
			t.Errorf("%s.%s @ %s: got %v, %v", row.object, row.field, row.api, visible, captured)
		}
	}
}
