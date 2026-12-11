package apextest

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The fixture records the sorted native key digest to detect a wrong entry
// even when the cardinality of the test-context inventory still agrees.
func TestPlainDeveloperSavedGlobalDescribeInventory(t *testing.T) {
	content, err := os.ReadFile(filepath.Join(whatIDTiebreakFixture, "saved-global-inventory.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	rows := strings.Split(strings.TrimSpace(string(content)), "\n")
	if len(rows) != 20 || rows[0] != "source_api\tcount\tsorted_keys_sha256" {
		t.Fatal("incomplete native inventory")
	}
	for i, row := range rows[1:] {
		fields := strings.Split(row, "\t")
		if len(fields) != 3 || fields[0] != strconv.Itoa(50+i)+".0" {
			t.Fatalf("invalid inventory row %d", i+2)
		}
		t.Run(fields[0], func(t *testing.T) {
			index := plainGlobalDescribeProject(t, fields[0], `{"edition":"Developer"}`)
			observed := plainGlobalDescribeIsTest(t, index)
			names := slices.Sorted(maps.Keys(observed))
			hash := sha256.Sum256([]byte(strings.Join(names, "\n") + "\n"))
			if strconv.Itoa(len(names)) != fields[1] || fmt.Sprintf("%x", hash) != fields[2] {
				t.Fatalf("native inventory count/hash %s/%s, Glade %d/%x", fields[1], fields[2], len(names), hash)
			}
		})
	}
}
