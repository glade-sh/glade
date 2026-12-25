package gladecli

import "github.com/glade-sh/glade/internal/apexast"

func init() {
	// Every shared parse is made again in the tests of this package.
	apexast.SetVerifyShared(true)
}
