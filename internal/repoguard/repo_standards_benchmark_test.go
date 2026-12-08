package repoguard

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

var (
	privatePatternSliceSink []privatePackagePattern
	privateFindingCountSink int
)

func TestPrivateExamplePackagePatternSetupReducesAllocations(t *testing.T) {
	legacy := testing.AllocsPerRun(20, func() {
		privatePatternSliceSink = buildPrivateExamplePackagePatterns()
	})
	cached := testing.AllocsPerRun(20, func() {
		privatePatternSliceSink = privateExamplePackagePatterns()
	})
	if cached*5 > legacy {
		t.Fatalf("cached pattern table allocations = %.1f, want at least 80%% below %.1f", cached, legacy)
	}
}

func BenchmarkRepoGuardPatternSetup(b *testing.B) {
	b.Run("decode-each-time", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			privatePatternSliceSink = buildPrivateExamplePackagePatterns()
		}
	})
	b.Run("reuse-decoded-set", func(b *testing.B) {
		b.ReportAllocs()
		for iteration := 0; iteration < b.N; iteration++ {
			privatePatternSliceSink = privateExamplePackagePatterns()
		}
	})
}

func BenchmarkRepoGuardPatternScan7354Files(b *testing.B) {
	files := syntheticRepoGuardTexts(7354)
	b.ReportAllocs()
	b.ResetTimer()
	for iteration := 0; iteration < b.N; iteration++ {
		findings := 0
		for _, text := range files {
			if privateExamplePackageFinding(text) != "" {
				findings++
			}
		}
		privateFindingCountSink = findings
	}
}

func syntheticRepoGuardTexts(count int) []string {
	files := make([]string, count)
	for index := range files {
		files[index] = fmt.Sprintf("docs/example-%d.md macrodata-apex refinement-local", index)
	}
	files[count/2] = `Namespace: "Zq" SetCurrentNamespace("Zq") desk-kit-tools Object.zq__Thing`
	return files
}

func BenchmarkPublicCatalogScan(b *testing.B) {
	const rel = "internal/apextest/testdata/conformance/standard_describe_profiles/P5/api62/default/describes.json.gz"
	data, err := os.ReadFile(filepath.Join(canonicalRepoRoot, rel))
	if err != nil {
		b.Fatal(err)
	}
	file := repoScanFile{rel: rel, text: string(data)}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		scan := scanTrackedFileForPublicData(file, campaignNameMatcher(campaignNameTable), scanPublicAsset)
		if scan.err != nil || len(scan.campaign)+len(scan.release)+len(scan.campaignPath) != 0 {
			b.Fatal("unexpected public catalog findings or decode error")
		}
	}
}
