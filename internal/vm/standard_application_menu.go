package vm

import (
	"fmt"

	"github.com/glade-sh/glade/internal/storage"
)

// Standard User's Enterprise menu in system-mode runAs queries. Project
// application grants change the custom rows independently of these entries.
var enterpriseStandardUserMenu = [...]struct {
	name, label string
	order       int
}{
	{"Sales", "Sales", 3},
	{"Service", "Service", 4},
	{"Marketing", "Marketing CRM Classic", 5},
	{"Chatter", "Salesforce Chatter", 6},
	{"Community", "Community", 7},
	{"AllTabSet", "All Tabs", 18},
	{"LightningSales", "Sales", 19},
	{"LightningBolt", "Bolt Solutions", 22},
	{"SalesforceCMS", "Digital Experiences", 23},
	{"OnlineSales", "Your Account", 25},
	{"SalesCloudMobile", "Sales Cloud Mobile", 28},
	{"Approvals", "Approvals", 29},
	{"ScaleTestApp", "Scale Test", 34},
	{"SecurityHub", "Security Center", 35},
	{"DataGovernanceConsole", "Policy Center", 36},
	{"MSJApp", "My Service Journey", 39},
	{"CommandCenterApp", "Command Center", 40},
}

func addStandardApplicationMenu(records map[storage.ID]storage.Record) {
	present := make(map[string]bool, len(records))
	for _, row := range records {
		if row.Fields["Type"].String == "TabSet" {
			present[row.Fields["Name"].String] = true
		}
	}
	for _, app := range enterpriseStandardUserMenu {
		if present[app.name] {
			continue
		}
		// Keep stock links stable when a grant changes the custom rows in view.
		key := fmt.Sprintf("standard%04d", app.order)
		id := storage.ID("0DS" + key)
		if _, exists := records[id]; exists {
			continue
		}
		records[id] = storage.Record{ID: id, Object: "AppMenuItem", Fields: map[string]storage.Value{
			"Name":          storage.StringValue(app.name),
			"Label":         storage.StringValue(app.label),
			"Type":          storage.StringValue("TabSet"),
			"ApplicationId": storage.IDValue(storage.ID("02u" + key)),
			"SortOrder":     storage.IntegerValue(int64(app.order)),
		}}
	}
}
