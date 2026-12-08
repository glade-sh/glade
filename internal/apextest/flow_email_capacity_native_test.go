package apextest

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// Each capacity line records the org-wide SingleEmail balance sampled outside
// the Apex transaction. Keep it independent of the expected save result.
func flowNativeEmailBalances(t *testing.T, fixture string) map[[2]string]*int {
	t.Helper()
	return flowNativeBalancesByRecord(t, fixture, "capacity")
}

func flowNativeRepeatEmailBalances(t *testing.T, fixture string) map[[2]string]*int {
	t.Helper()
	return flowNativeBalancesByRecord(t, fixture, "repeat-capacity")
}

func flowNativeBalancesByRecord(t *testing.T, fixture, record string) map[[2]string]*int {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixture, "RUN-FACTS.txt"))
	if err != nil {
		t.Fatal(err)
	}
	balances := make(map[[2]string]*int)
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, record+"\t") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 5 {
			t.Fatalf("invalid capacity sample %q", line)
		}
		key := [2]string{cols[1], cols[2]}
		value, err := strconv.Atoi(cols[3])
		if _, duplicate := balances[key]; err != nil || duplicate {
			t.Fatalf("invalid or duplicate capacity sample %q", line)
		}
		balances[key] = &value
	}
	return balances
}
