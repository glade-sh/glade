package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
)

func TestInnerTypeReceiverNativeConformanceAPIThrough62Anonymous(t *testing.T) {
	checkInnerTypeReceiver(t, "anonymous", apexversion.Range{Since: 0, Until: 63})
}

func TestInnerTypeReceiverNativeConformanceAPI63To67Anonymous(t *testing.T) {
	checkInnerTypeReceiver(t, "anonymous", apexversion.Range{Since: 63, Until: 68})
}

func TestInnerTypeReceiverNativeConformanceAPI68AndLaterAnonymous(t *testing.T) {
	checkInnerTypeReceiver(t, "anonymous", apexversion.Range{Since: 68, Until: 0})
}
