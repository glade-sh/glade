package storage

import (
	"sync"
	"sync/atomic"
	"time"
)

// timeZones keeps what time.LoadLocation returned for a name. Loading reads
// and parses the zone file. Names come from user records and settings, so the
// limit only guards against a program that makes them up.
var timeZones struct {
	byName sync.Map
	count  atomic.Int64
}

const timeZoneLimit = 2048

type loadedTimeZone struct {
	location *time.Location
	err      error
}

// LoadTimeZone is time.LoadLocation without reading the zone file again for a
// name it has seen. Every SOQL query of a user with a time zone asks for one.
func LoadTimeZone(name string) (*time.Location, error) {
	switch name {
	case "", "UTC", "Local":
		// No file is read, and a program can replace time.Local.
		return time.LoadLocation(name)
	}
	if known, ok := timeZones.byName.Load(name); ok {
		zone := known.(loadedTimeZone)
		return zone.location, zone.err
	}
	location, err := time.LoadLocation(name)
	if timeZones.count.Load() < timeZoneLimit {
		if _, loaded := timeZones.byName.LoadOrStore(name, loadedTimeZone{location, err}); !loaded {
			timeZones.count.Add(1)
		}
	}
	return location, err
}
