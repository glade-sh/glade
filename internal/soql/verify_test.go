package soql

import (
	"fmt"
	"os"
	"testing"

	"github.com/glade-sh/glade/internal/storage"
)

func TestMain(m *testing.M) {
	storage.SetNameVerification(true)
	storage.SetRecordsTokenVerification(true)
	code := m.Run()
	for _, fault := range storage.TakeRecordsTokenFaults() {
		fmt.Fprintf(os.Stderr, "soql: %s\n", fault)
		code = 1
	}
	os.Exit(code)
}
