package apextest

import "testing"

var probeReviewMultiprocess = processBuilderProbe{
	layers: []string{"shapes", "review", "review_multiprocess"},
	class:  "FernCases",
	named:  []string{"multiprocess"},
}

func TestProcessBuilderReviewMultiprocessAnonymousNativeConformance(t *testing.T) {
	probeReviewMultiprocess.check(t, "anonymous")
}

func TestProcessBuilderReviewMultiprocessNamedNativeConformance(t *testing.T) {
	probeReviewMultiprocess.check(t, "istest")
}
