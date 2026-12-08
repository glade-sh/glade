package soql

import (
	"strings"
	"testing"
	"time"
)

// malformedSOQLSeeds are go-fuzz style seeds: truncated clauses, stray
// punctuation, deep nesting, bad literals and odd bytes.
var malformedSOQLSeeds = []string{
	"", " ", "\x00", "SELECT", "SELECT FROM", "SELECT Id FROM", "SELECT Id FROM Account WHERE",
	"SELECT Id FROM Account WHERE Id =", "SELECT Id FROM Account WHERE (", "SELECT Id FROM Account WHERE ((((((",
	"SELECT Id FROM Account WHERE Name IN", "SELECT Id FROM Account WHERE Name IN (", "SELECT Id FROM Account WHERE Name IN ()",
	"SELECT Id FROM Account WHERE Id IN (SELECT", "SELECT Id FROM Account WHERE Id IN (SELECT Id FROM",
	"SELECT Id FROM Account LIMIT", "SELECT Id FROM Account LIMIT -1", "SELECT Id FROM Account LIMIT 99999999999999999999",
	"SELECT Id FROM Account OFFSET", "SELECT Id FROM Account OFFSET 99999999999999999999", "SELECT Id FROM Account ORDER BY", "SELECT Id FROM Account ORDER BY Name NULLS",
	"SELECT Id FROM Account GROUP BY", "SELECT Id FROM Account GROUP BY ROLLUP(", "SELECT Id FROM Account GROUP BY CUBE()", "SELECT COUNT( FROM Account",
	"SELECT COUNT(Id FROM Account", "SELECT (SELECT FROM Contacts) FROM Account", "SELECT (SELECT Id FROM Contacts FROM Account",
	"SELECT TYPEOF", "SELECT TYPEOF What WHEN", "SELECT TYPEOF What WHEN Account THEN", "SELECT TYPEOF What END FROM Event",
	"SELECT FIELDS( FROM Account", "SELECT FIELDS(ALL) FROM Account", "SELECT toLabel( FROM Account", "SELECT convertCurrency() FROM Account",
	"SELECT FORMAT(", "SELECT DISTANCE(", "SELECT Id FROM Account WHERE DISTANCE(a, GEOLOCATION(1,2), 'km') <", "SELECT Id FROM Account WHERE GEOLOCATION(",
	"SELECT Id FROM Account WHERE CreatedDate = LAST_N_DAYS:", "SELECT Id FROM Account WHERE CreatedDate = LAST_N_DAYS:99999999999999999999",
	"SELECT Id FROM Account WHERE CreatedDate = N_DAYS_AGO:-1", "SELECT Id FROM Account WHERE CreatedDate = 2020-13-45", "SELECT Id FROM Account WHERE CreatedDate = 2020-01-01T25:61:61Z",
	"SELECT Id FROM Account WHERE CreatedDate = 99999-01-01", "SELECT Id FROM Account WHERE Name = 'unterminated", "SELECT Id FROM Account WHERE Name = '\\",
	"SELECT Id FROM Account WHERE Name = :", "SELECT Id FROM Account WHERE Name = :a.b.c.d.e", "SELECT Id FROM Account WHERE Name LIKE", "SELECT Id FROM Account WHERE NOT",
	"SELECT Id FROM Account WHERE Name = 'a' AND", "SELECT Id FROM Account WHERE Name = 'a' OR OR", "SELECT Id FROM Account USING SCOPE", "SELECT Id FROM Account USING SCOPE x",
	"SELECT Id FROM Account WITH", "SELECT Id FROM Account WITH SECURITY_ENFORCED", "SELECT Id FROM Account WITH DATA CATEGORY", "SELECT Id FROM Account WITH DATA CATEGORY A AT",
	"SELECT Id FROM Account WITH DATA CATEGORY A AT (", "SELECT Id FROM Account WITH USER_MODE", "SELECT Id FROM Account WITH SPELL_CORRECTION", "SELECT Id FROM Account FOR",
	"SELECT Id FROM Account FOR UPDATE UPDATE", "SELECT Id FROM Account FOR VIEW", "SELECT Id FROM Account FOR REFERENCE", "SELECT Id FROM Account ALL ROWS", "SELECT Id FROM Account ALL",
	"SELECT Id FROM Account a, a.Contacts", "SELECT Id FROM Account.Contacts", "SELECT Id FROM Account.", "SELECT .Id FROM Account", "SELECT a. FROM Account a", "SELECT a..b FROM Account a",
	"SELECT Id,, Name FROM Account", "SELECT , FROM Account", "SELECT Id FROM Account HAVING", "SELECT COUNT(Id) FROM Account HAVING COUNT(Id) >", "SELECT COUNT(Id) FROM Account GROUP BY Name HAVING",
	"SELECT Id FROM Account WHERE Id = NULL AND Name = NULL OR (", "SELECT Id FROM Account WHERE Id INCLUDES (", "SELECT Id FROM Account WHERE P INCLUDES ('a;b', ", "SELECT Id FROM Account WHERE P EXCLUDES",
	"SELECT Id FROM Account WHERE Id = 1e999", "SELECT Id FROM Account WHERE Amount = 1.2.3", "SELECT Id FROM Account WHERE Amount = -", "SELECT Id FROM Account WHERE Amount = USD", "SELECT Id FROM Account WHERE Amount = USD-1",
	"SELECT Id FROM Account WHERE Amount = USD1.5e", "SELECT Id FROM Account WHERE CALENDAR_YEAR(", "SELECT CALENDAR_YEAR(CreatedDate) FROM Account GROUP BY CALENDAR_YEAR(CreatedDate)",
	"SELECT Id FROM Account WHERE FISCAL_QUARTER(CreatedDate) = 9", "SELECT SUM(", "SELECT MAX(Id) m, MIN(Id) m FROM Account", "SELECT Id i, Id i FROM Account", "SELECT Id FROM Account a b c",
	"SELECT Id FROM Account WHERE Id IN :", "SELECT Id FROM Account WHERE Id IN :ids", "SELECT Id FROM Account WHERE Id NOT IN (SELECT AccountId FROM Contact WHERE Id NOT IN (SELECT ContactId FROM Case WHERE Id IN (SELECT",
	"[SELECT Id FROM Account]", "SELECT Id FROM Account", "SELECT Id FROM Account\x00", "SELECT \xff\xfe FROM Account", "SELECT Id FROM \xe2\x80", "/* c */", "-- c", "SELECT /* Id FROM Account",
	"FIND", "FIND {", "FIND {x} IN", "FIND {x} RETURNING", "FIND {x} RETURNING Account(", "FIND {x} RETURNING Account(Id WHERE", "FIND {x} RETURNING Account(Id ORDER BY", "FIND {x} RETURNING Account(Id LIMIT",
	"FIND {x} WITH", "FIND {x} WITH SNIPPET (", "FIND {x} WITH HIGHLIGHT", "FIND {x} WITH NETWORK", "FIND {x} WITH PRICEBOOKID", "FIND {x} WITH DIVISION =", "FIND {x} WITH DATA CATEGORY", "FIND {x} LIMIT", "FIND {x} UPDATE", "FIND {x} UPDATE TRACKING, VIEWSTAT",
	"FIND {" + strings.Repeat("(", 5000), "SELECT Id FROM Account WHERE " + strings.Repeat("(", 5000), "SELECT Id FROM Account WHERE " + strings.Repeat("NOT ", 5000) + "Id = null",
	"SELECT Id FROM Account WHERE Id IN " + strings.Repeat("(SELECT Id FROM Account WHERE Id IN ", 500), "SELECT " + strings.Repeat("(SELECT Id FROM Contacts) ,", 2000) + "Id FROM Account",
}

func TestParseMalformedInputNeverPanics(t *testing.T) {
	now := time.Date(2024, 2, 29, 12, 0, 0, 0, time.UTC)
	for _, seed := range malformedSOQLSeeds {
		for _, input := range []string{seed, strings.ToLower(seed), seed + " ", " " + seed} {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Errorf("Parse panic %v on %.200q", r, input)
					}
				}()
				_, _ = ParseAt(input, now)
				_, _ = ParseAtWithFiscalYearStartMonthAndTimeZone(input, now, 13, "Nope/Zone")
				_, _ = ParseAtWithFiscalYearStartMonthAndTimeZone(input, now, -3, "")
				_ = IsSOSLFind(input)
			}()
		}
	}
}
