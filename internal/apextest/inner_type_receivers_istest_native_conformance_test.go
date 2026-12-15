package apextest

import (
	"testing"

	"github.com/glade-sh/glade/internal/apexversion"
)

func TestInnerTypeReceiverNativeConformanceAPIThrough62IsTest(t *testing.T) {
	checkInnerTypeReceiver(t, "isTest", apexversion.Range{Since: 0, Until: 63})
}

func TestInnerTypeReceiverNativeConformanceAPI63To67IsTest(t *testing.T) {
	checkInnerTypeReceiver(t, "isTest", apexversion.Range{Since: 63, Until: 68})
}

func TestInnerTypeReceiverNativeConformanceAPI68AndLaterIsTest(t *testing.T) {
	checkInnerTypeReceiver(t, "isTest", apexversion.Range{Since: 68, Until: 0})
}
