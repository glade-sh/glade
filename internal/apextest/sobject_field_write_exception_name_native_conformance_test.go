package apextest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glade-sh/glade/internal/testreport"
)

func TestSObjectFieldWriteExceptionNameNativeConformance(t *testing.T) {
	const family = "standard-named-field-write-version"
	for _, row := range nativeReportedExceptionRows(t, family, 6) {
		t.Run(row[0]+"/"+row[1], func(t *testing.T) {
			class, _, _ := strings.Cut(row[4], ".")
			dir := filepath.Join("testdata", "conformance", family)
			if class == "C1SelfUpdate" {
				dir = filepath.Join("testdata", "conformance", "user_self_update", "project", "force-app", "main", "default", "classes")
			}
			source, err := os.ReadFile(filepath.Join(dir, class+".cls"))
			if err != nil {
				t.Fatal(err)
			}
			index := nativeBoundaryIndex(t, row[1], map[string]string{class: string(source)}, nil)
			assertNativeReportedException(t, runReportedExceptionMethod(t, index, row[4]), row[5])
		})
	}
	t.Run("neighbors", func(t *testing.T) {
		index := nativeBoundaryIndex(t, "68.0", map[string]string{
			"ProjectErrors": `public class ProjectErrors { public class SObjectException extends Exception {} }`,
			"WriteNeighborsTest": `@IsTest private class WriteNeighborsTest {
				@IsTest static void writable() {
					Account row = new Account();
					row.Name = 'writable';
					System.assertEquals('writable', row.Name);
				}
				@IsTest static void custom() {
					throw new ProjectErrors.SObjectException('custom write');
				}
			}`,
		}, nil)
		if writable := runReportedExceptionMethod(t, index, "WriteNeighborsTest.writable"); writable.Status != testreport.StatusPass {
			t.Fatalf("writable neighbor: %+v", writable.Problem)
		}
		if custom := runReportedExceptionMethod(t, index, "WriteNeighborsTest.custom"); custom.Problem == nil || custom.Problem.Type != "ProjectErrors.SObjectException" || custom.Problem.Message != "custom write" {
			t.Fatalf("custom exception report: %+v", custom.Problem)
		}
	})
}
