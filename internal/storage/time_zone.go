package storage

import (
	"time"

	"github.com/glade-sh/glade/internal/tzdata"
)

// LoadTimeZone is time.LoadLocation on the time zone database inside Glade,
// without reading a zone again for a name it has seen. Every SOQL query of a
// user with a time zone asks for one.
func LoadTimeZone(name string) (*time.Location, error) {
	return tzdata.Load(name)
}
