// Package permhint words Glade's hint about missing rights. The hint is Glade's
// own addition to a failure report: it never changes what Apex sees. It is
// built only when a failure is reported.
package permhint

import (
	"fmt"
	"strings"
)

// MaxRights is the most rights one hint names.
const MaxRights = 10

// Access names what was refused on the object, field or record.
type Access string

const (
	Read   Access = "read"
	Create Access = "create"
	Edit   Access = "edit"
	Delete Access = "delete"
)

// Right is one refused right. A field right has Field, a record right RecordID.
type Right struct {
	Object   string
	Field    string
	RecordID string
	Access   Access
	// Via is the lookup or master field that names the record of a record right.
	// Empty means the record that the statement writes.
	Via string
	// UserPermission marks an object without object permissions of its own: View
	// Setup and Configuration opens it.
	UserPermission bool
	// Source says what refused it, for the reader.
	Source string
}

// User is the user a right was refused to, as at the refusal.
type User struct {
	Name           string
	Profile        string
	PermissionSets []string
}

// Refused is a refused right and who in the org grants it.
type Refused struct {
	Right
	// PermissionSets and Profiles have an entry that grants the right.
	PermissionSets []string
	Profiles       []string
	// StandardProfiles is filled only when the two lists above are empty.
	StandardProfiles []string
}

// Group is the rights refused to one user.
type Group struct {
	User   User
	Rights []Refused
}

// Report is what one failure has to explain.
type Report struct {
	// Quiet marks refusals that did not end the test by themselves.
	Quiet  bool
	Groups []Group
}

func (r Refused) grantors() string {
	var parts []string
	if len(r.PermissionSets) > 0 {
		parts = append(parts, plural("permission set", r.PermissionSets))
	}
	if len(r.Profiles) > 0 {
		parts = append(parts, plural("profile", r.Profiles))
	}
	granted := strings.Join(parts, " and ")
	switch {
	case r.UserPermission:
		return "the object has no permissions of its own; View Setup and Configuration in the profile or a permission set opens it"
	case r.RecordID != "":
		text := "the owner has it, or a share or sharing rule gives it"
		if r.Access == Delete {
			text = "the owner has it, or a role above the owner"
		}
		if granted != "" {
			text += "; access to all records is granted by " + granted
		}
		return text
	case granted == "" && len(r.StandardProfiles) > 0:
		return "granted by " + plural("standard profile", r.StandardProfiles)
	case granted == "":
		return "no permission set or profile of the org lists it in its permissions"
	}
	return "granted by " + granted
}

func plural(noun string, names []string) string {
	if len(names) > 1 {
		noun += "s"
	}
	const most = 5
	if len(names) > most {
		return noun + " " + strings.Join(names[:most], ", ") + fmt.Sprintf(" and %d more", len(names)-most)
	}
	return noun + " " + strings.Join(names, ", ")
}

func (r Right) describe() string {
	switch {
	case r.Via != "":
		return fmt.Sprintf("%s access to %s record %s, named in %s", r.Access, r.Object, r.RecordID, r.Via)
	case r.RecordID != "":
		return fmt.Sprintf("%s access to %s record %s", r.Access, r.Object, r.RecordID)
	case r.Field != "":
		return fmt.Sprintf("%s field %s.%s", r.Access, r.Object, r.Field)
	default:
		return fmt.Sprintf("%s object %s", r.Access, r.Object)
	}
}

func (u User) describe() string {
	name := u.Name
	if name == "" {
		name = "the running user"
	}
	profile := u.Profile
	if profile == "" {
		profile = "unknown"
	}
	sets := "none"
	if len(u.PermissionSets) > 0 {
		sets = strings.Join(u.PermissionSets, ", ")
	}
	return fmt.Sprintf("user %s (profile %s; permission sets: %s)", name, profile, sets)
}

// Text words the report, or returns "" when there is nothing to say.
func Text(report Report) string {
	var out strings.Builder
	named, more := 0, 0
	for _, group := range report.Groups {
		if len(group.Rights) == 0 {
			continue
		}
		if named >= MaxRights {
			more += len(group.Rights)
			continue
		}
		if out.Len() > 0 {
			out.WriteByte('\n')
		}
		if report.Quiet {
			fmt.Fprintf(&out, "Glade hint, may be related: earlier in this test, %s was refused:", group.User.describe())
		} else {
			fmt.Fprintf(&out, "Glade hint: %s lacks:", group.User.describe())
		}
		for _, right := range group.Rights {
			if named >= MaxRights {
				more++
				continue
			}
			named++
			fmt.Fprintf(&out, "\n  - %s", right.describe())
			if right.Source != "" {
				fmt.Fprintf(&out, " (%s)", right.Source)
			}
			out.WriteString(": " + right.grantors())
		}
	}
	if more > 0 {
		fmt.Fprintf(&out, "\n  and %d more", more)
	}
	return out.String()
}
