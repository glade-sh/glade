package soql_test

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/glade-sh/glade/internal/soql"
	"github.com/glade-sh/glade/internal/storage"
)

func readStoredNameTSV(t *testing.T, name string) [][]string {
	t.Helper()
	data, err := os.ReadFile("testdata/profile_stored_name_order/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var rows [][]string
	for _, line := range strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")[1:] {
		rows = append(rows, strings.Split(line, "\t"))
	}
	return rows
}

// Each row holds one org's profile names in label order and, per query, the
// positions of the rows Salesforce returned. An org answers in stored-name order
// or, for the first minutes of its life, in label order at every query. Glade
// models the settled org.
func TestProfileStoredNameOrderNativeConformance(t *testing.T) {
	queries := map[string]string{}
	for _, row := range readStoredNameTSV(t, "queries.tsv") {
		queries[row[0]+"/"+row[1]] = row[2]
	}
	settled := map[string]int{}
	compared := 0
	for i, row := range readStoredNameTSV(t, "org.tsv") {
		where := fmt.Sprintf("org.tsv:%d %s isTest %s", i+2, row[1], row[2])
		fields := strings.Split(row[3], "|")
		names := strings.Split(strings.TrimPrefix(fields[len(fields)-1], "names="), ",")
		admin := strconv.Itoa(slices.Index(names, "System Administrator"))
		first, _, _ := strings.Cut(fields[0], "=")
		if first == "" {
			t.Fatalf("%s: no observation", where)
		}
		windowed := false
		for _, field := range fields {
			if key, value, _ := strings.Cut(field, "="); (key == "st0" || key == "l1" || key == "plain1") && value == admin {
				windowed = true
			}
		}
		if !windowed {
			continue
		}
		settled[row[0]]++
		org := profileNameOrg(names)
		for _, field := range fields[:len(fields)-1] {
			key, want, _ := strings.Cut(field, "=")
			text, ok := queries[row[1]+"/"+key]
			if !ok && want != "" {
				t.Fatalf("%s: no query for %s", where, key)
			}
			if !ok || strings.Contains(want, ":") || !profileNameQueryModeled(text) {
				continue
			}
			result, err := soql.ParseAndExecute(org, bindProfileQuery(text, names))
			if err != nil {
				t.Fatalf("%s %s: %v", where, text, err)
			}
			var got []string
			for _, record := range result.Records {
				position, _ := strconv.Atoi(string(record.ID)[3:15])
				got = append(got, strconv.Itoa(position-1000))
			}
			// Salesforce breaks a label tie by an order the observation does not
			// hold; a stored-name window breaks it by Id.
			positions := strings.Split(want, ",")
			if positions[0] != admin && len(got) == len(positions) {
				for j := range got {
					a, _ := strconv.Atoi(got[j])
					b, _ := strconv.Atoi(positions[j])
					if names[a] == names[b] {
						got[j] = positions[j]
					}
				}
			}
			if strings.Join(got, ",") != want {
				t.Errorf("%s %s = %v, native %s", where, text, got, want)
			}
			compared++
		}
	}
	if len(settled) < 3 || compared < 1000 {
		t.Fatalf("settled captures %v, compared %d queries", settled, compared)
	}
}

// Rows without ORDER BY Name first follow orders this rule does not cover, and
// the rebuilt org has no license names, descriptions, permissions, user type
// values or child users.
func profileNameQueryModeled(text string) bool {
	for _, absent := range []string{"UserLicense.", "Description", "Permissions", "CreatedBy.", "LastViewed", "FROM Users"} {
		if strings.Contains(text, absent) {
			return false
		}
	}
	return strings.Contains(text, "FROM Profile") && strings.Contains(text, "ORDER BY Name") &&
		(!strings.Contains(text, "UserType") || strings.Contains(text, "UserType != null"))
}

var profileHourBind = regexp.MustCompile(`:h(\d+)`)

// bindProfileQuery writes the capture class's bind values as literals.
func bindProfileQuery(text string, names []string) string {
	ids := func(positions ...int) string {
		var out []string
		for _, i := range positions {
			out = append(out, "'"+string(profileTestID(i))+"'")
		}
		return "(" + strings.Join(out, ",") + ")"
	}
	var last []int
	for i := len(names) - 1; i >= 0; i-- {
		last = append(last, i)
	}
	admin := slices.Index(names, "System Administrator")
	text = strings.ReplaceAll(text, "!= :sa", "!= '"+string(profileTestID(admin))+"'")
	text = strings.ReplaceAll(text, ":sp", ids(admin))
	text = strings.ReplaceAll(text, ":hf", ids(last[:20]...))
	text = strings.ReplaceAll(text, ":mo", ids(last[:min(33, len(last))]...))
	return profileHourBind.ReplaceAllStringFunc(text, func(bind string) string {
		hours, _ := strconv.Atoi(bind[2:])
		return time.Now().UTC().Add(time.Duration(hours) * time.Hour).Format(time.RFC3339)
	})
}

func profileTestID(position int) storage.ID {
	return storage.ID(fmt.Sprintf("00e%012dAAA", 1000+position))
}

func profileNameOrg(names []string) storage.OrgState {
	org := storage.NewOrgState()
	storage.EnsureStandardObject(&org, "Profile")
	storage.EnsureStandardObject(&org, "User")
	// The captured orgs were minutes old.
	created := time.Now().UTC().Add(-time.Second).Format("2006-01-02T15:04:05.000Z")
	system := storage.SystemFields{CreatedDate: created, LastModifiedDate: created, SystemModstamp: created,
		CreatedByID: "005000000000001AAA", LastModifiedByID: "005000000000001AAA"}
	for i, name := range names {
		id := profileTestID(i)
		org.Objects["Profile"].Records[id] = storage.Record{ID: id, Object: "Profile", Fields: map[string]storage.Value{
			"Name": storage.StringValue(name), "UserType": storage.StringValue("Standard"),
			"UserLicenseId": storage.StringValue(fmt.Sprintf("100%012dAAA", 1000+i)),
		}, System: system}
	}
	return org
}
