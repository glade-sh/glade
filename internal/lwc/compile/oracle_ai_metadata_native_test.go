package compile

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type oracleObservation struct {
	Success bool `json:"success"`
	Errors  []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// replayOracleFamily checks every captured deploy observation against the
// local bundle compiler, preserving each oracle's declared bundle API.
func replayOracleFamily(t *testing.T, family, bundle string, expectedRows int) {
	t.Helper()
	requireLWCCompilerToolchain(t)
	dir := filepath.Join("testdata", "oracle", family)
	f, err := os.Open(filepath.Join(dir, "org.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	reader := csv.NewReader(f)
	reader.Comma = '\t'
	rows, err := reader.ReadAll()
	if err != nil || len(rows) != expectedRows+1 || strings.Join(rows[0], ",") != "id,api,route,observation" {
		t.Fatalf("invalid oracle table: %d rows: %v", len(rows), err)
	}
	rows = rows[1:]
	apiPattern := regexp.MustCompile(`<apiVersion>[^<]+</apiVersion>`)
	results := compileConformanceBatch(t, "68.0", len(rows), func(root string, index int) {
		source := filepath.Join(dir, bundle)
		target := filepath.Join(root, "force-app", "main", "default", "lwc", bundle)
		entries, err := os.ReadDir(source)
		if err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			if entry.IsDir() {
				t.Fatalf("unexpected fixture directory %s", entry.Name())
			}
			body, err := os.ReadFile(filepath.Join(source, entry.Name()))
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(entry.Name(), ".js-meta.xml") {
				body = apiPattern.ReplaceAll(body, []byte("<apiVersion>"+rows[index][1]+"</apiVersion>"))
			}
			writeCompileFixtureFile(t, filepath.Join(target, entry.Name()), string(body))
		}
	})
	for i, row := range rows {
		var native oracleObservation
		if row[2] != "metadata-deploy" || json.Unmarshal([]byte(row[3]), &native) != nil {
			t.Fatalf("invalid oracle row %v", row)
		}
		result := results[i]
		t.Run(fmt.Sprintf("API%s", row[1]), func(t *testing.T) {
			if native.Success {
				if result.Err != nil || len(result.Diagnostics) != 0 {
					t.Fatalf("native succeeded, local error %v diagnostics %v", result.Err, result.Diagnostics)
				}
				return
			}
			if len(native.Errors) != 1 || result.Err == nil {
				t.Fatalf("native errors %v, local error %v", native.Errors, result.Err)
			}
			if len(result.DeploymentDiagnostics) != 1 || result.DeploymentDiagnostics[0] != native.Errors[0].Message {
				t.Fatalf("native diagnostic %q, local diagnostics %q (error %v)", native.Errors[0].Message, result.DeploymentDiagnostics, result.Err)
			}
		})
	}
}

func TestOracleAIMetadataNativeConformance(t *testing.T) {
	replayOracleFamily(t, "lwc-ai-metadata-diagnostic", "oracleAiTag", 19)
}
