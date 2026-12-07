package server

import (
	"net/http"
	"strings"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func capturedLeadRESTRequest(r *http.Request, parts []string, version string) bool {
	major := capturedRESTMajor(version)
	return major >= 62 && major <= 64 && r.Method == http.MethodPost &&
		len(parts) == 5 && parts[3] == "sobjects" && parts[4] == "Lead" &&
		r.URL.EscapedPath() == "/services/data/v"+strings.TrimPrefix(version, "v")+"/sobjects/Lead"
}

func capturedLeadRESTQuery(query soql.Query) bool {
	where := query.Where
	if !strings.EqualFold(query.Object, "Lead") || len(query.Fields) != 2 ||
		!strings.EqualFold(query.Fields[0], "Status") || !strings.EqualFold(query.Fields[1], "IsUnreadByOwner") ||
		where == nil || where.Not || where.Op != "=" || !strings.EqualFold(where.Field, "Id") {
		return false
	}
	id := where.Value.ID
	if where.Value.Kind == storage.ValueString {
		id = storage.ID(where.Value.String)
	}
	return storage.ValidateID(id) == nil
}
