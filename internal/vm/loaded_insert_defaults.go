package vm

import "github.com/glade-sh/glade/internal/apexversion"

type loadedInsertDefault struct {
	name  string
	value Value
	since int
}

// These saved constructor captures retain the typed values and the order
// in which user-mode DML reports rejected fields.
var loadedInsertDefaultsByObject = map[string][]loadedInsertDefault{
	"Announcement": {{"IsArchived", Bool(false), 0}, {"SendEmails", Bool(false), 0}},
	"ContentVersion": {
		{"NegativeRatingCount", Int(0), 50},
		{"ContentSize", Int(0), 50},
		{"IsLatest", Bool(false), 50},
		{"PositiveRatingCount", Int(0), 50},
		{"RatingCount", Int(0), 50},
		{"ContentSizeLong", longIntValue(0), 66},
		{"PublishStatus", String("U"), 50},
	},
	"FeedItem": {
		{"HasContent", Bool(false), 50}, {"HasVerifiedComment", Bool(false), 50},
		{"HasFeedEntity", Bool(false), 50}, {"HasLink", Bool(false), 50}, {"IsClosed", Bool(false), 50},
	},
	"Lead": {
		{"DoNotCall", Bool(false), 50}, {"HasOptedOutOfEmail", Bool(false), 50}, {"HasOptedOutOfFax", Bool(false), 50},
	},
	"Task": {{"IsArchived", Bool(false), 50}, {"IsHighPriority", Bool(false), 50}, {"IsClosed", Bool(false), 50}},
	"User": {
		{"HasUserVerifiedPhone", Bool(false), 63}, {"HasUserVerifiedEmail", Bool(false), 63},
		{"IsExtIndicatorVisible", Bool(false), 50}, {"IsProfilePhotoActive", Bool(false), 50},
	},
}

func (vm *VM) loadedInsertDefaults(object string) ([]loadedInsertDefault, int) {
	defaults := loadedInsertDefaultsByObject[object]
	if len(defaults) == 0 || object != "Announcement" && !vm.plainDeveloperFieldOrderTest() {
		return nil, 0
	}
	api, _ := apexversion.Major(vm.currentMethod.APIVersion)
	return defaults, api
}
