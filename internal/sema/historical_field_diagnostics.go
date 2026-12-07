package sema

import (
	"github.com/glade-sh/glade/internal/apexversion"
	"github.com/glade-sh/glade/internal/diagnostic"
	"github.com/glade-sh/glade/internal/typesys"
)

const historicalApexFieldDiagnostic = "GLADESEMA_HISTORICAL_FIELD"

func historicalApexFieldAPI(version string) bool {
	return (apexversion.Range{Since: 50, Until: 62}).Allows(version)
}

// HistoricalFieldDiagnostics returns source-version field rejections in
// saved classes and triggers registered for an anonymous execution.
func HistoricalFieldDiagnostics(index typesys.Index, artifacts *typesys.BuildArtifacts) []diagnostic.Diagnostic {
	for _, typ := range index.Types {
		if typ.HasSourceSnapshot() && historicalApexFieldAPI(typ.EffectiveAPIVersion) {
			return historicalFieldDiagnostics(index, artifacts)
		}
	}
	for _, trigger := range index.Triggers {
		if trigger.HasSourceSnapshot() && historicalApexFieldAPI(trigger.EffectiveAPIVersion) {
			return historicalFieldDiagnostics(index, artifacts)
		}
	}
	return nil
}

func historicalFieldDiagnostics(index typesys.Index, artifacts *typesys.BuildArtifacts) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, item := range AnalyzeWithOptions(index, AnalyzeOptions{Diagnostics: true, BuildArtifacts: artifacts}).Diagnostics {
		if item.Code == historicalApexFieldDiagnostic || item.HistoricalQueryField {
			out = append(out, item)
		}
	}
	return out
}
