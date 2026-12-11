package vm

import "testing"

func TestBlobPDFNativeInlineRuns(t *testing.T) {
	testBlobPDFLayout(t, "mixed", "malformed", "plain")
}

func TestBlobPDFNativeInlineAdvances(t *testing.T) {
	testBlobPDFLayout(t,
		"inlineA", "inlineABC", "inlineBold", "inlineEmpty", "inlineFourM", "inlineII", "inlineIXI",
		"inlineParentRuns", "inlinePrefixABC", "inlinePrefixFourM", "inlinePrefixII", "inlinePrefixM",
		"inlinePrefixRootText", "inlinePrefixSpace", "inlinePrefixText", "inlinePrefixX",
		"inlinePrefixXX", "inlineRoot", "inlineRootText", "inlineRootTextText", "inlineSpace",
		"inlineSpan", "inlineText", "inlineTextText", "inlineTwins", "inlineWhole", "inlineWidgetBold",
		"inlineWidgetSpan", "inlineX", "inlineXX",
	)
}
