package apextest

import "testing"

func TestCurrencyDisplayEmptyNativeConformance(t *testing.T) {
	runSObjectJSON2NativeConformance(t, "testdata/conformance/currency_display_empty",
		"CurrencyDisplayEmptyProbe", "CURRENCY_EMPTY|", "", "aliased unaliased raw clearedAliased clearedUnaliased clearedRaw", "get", "json")
}
