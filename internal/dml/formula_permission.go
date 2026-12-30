package dml

import "github.com/glade-sh/glade/internal/storage"

func (p *formulaParser) customPermissionGranted(name string) bool {
	userID := p.userID
	fields := p.permissionUserFields
	if userID == "" && p.org != nil {
		userID, fields = p.org.FormulaContext()
	}
	if userID == "" {
		userID = storage.DefaultUserID
	}
	var sources []storage.GrantSource
	if p.permissionSources != nil {
		sources = p.permissionSources(userID)
	} else {
		sources = storage.UserGrantsAt(p.org, storage.UserGrantsQuestion{User: userID}).Sources
	}
	return storage.CustomPermissionGranted(p.org, userID, fields, name, sources)
}

// userGrants returns the permission sets that count for the user now.
func (e *Engine) userGrants(userID storage.ID) *storage.UserGrants {
	if e.PermissionSources != nil {
		return e.PermissionSources(userID)
	}
	return storage.UserGrantsAt(e.Org, storage.UserGrantsQuestion{User: userID, Now: e.Now})
}

// formulaPermissionSources answers $Permission in the rules, flows and formulas
// of a save.
func (e *Engine) formulaPermissionSources(userID storage.ID) []storage.GrantSource {
	return e.userGrants(userID).Sources
}
