package server

import (
	"time"

	"github.com/glade-sh/glade/internal/storage"
	"github.com/glade-sh/glade/internal/tzdata"
)

// recordTimeContext captures the current user's display settings once per request.
// A nil location preserves list's unknown-zone behavior; LDS uses UTC instead.
type recordTimeContext struct {
	location *time.Location
	locale   string
}

func newRecordTimeContext(org *storage.OrgState) recordTimeContext {
	if org == nil {
		return recordTimeContext{}
	}
	// A request's view holds only what its user may read, so it carries the
	// display settings apart from the User rows.
	var user storage.Record
	if org.DisplayUser != nil {
		user = *org.DisplayUser
	} else {
		user = (&Server{Org: org}).currentUser(nil, "")
	}
	zone := userString(user, "TimeZoneSidKey", "")
	var location *time.Location
	if zone != "" {
		location, _ = tzdata.Load(zone)
	}
	return recordTimeContext{location: location, locale: userString(user, "LocaleSidKey", "")}
}

// userZone is the time zone of user, or that of the org's own user.
func userZone(user storage.Record, org *storage.OrgState) *time.Location {
	if name := userString(user, "TimeZoneSidKey", ""); name != "" {
		if zone, err := tzdata.Load(name); err == nil {
			return zone
		}
	}
	return newRecordTimeContext(org).ldsLocation()
}

func (context recordTimeContext) ldsLocation() *time.Location {
	if context.location == nil {
		return time.UTC
	}
	return context.location
}

func (context recordTimeContext) listDisplay(value string) any {
	if context.locale != "en_US" || context.location == nil {
		return nil
	}
	stamp, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return nil
	}
	return stamp.In(context.location).Format("1/2/2006, 3:04 PM")
}
