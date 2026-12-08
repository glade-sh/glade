package vm

import "testing"

// Native rows (pagination_cursor_fetch/org.tsv, saved-class @IsTest runs at
// APIs 62.0/66.0/67.0): creating a pagination cursor charges no ordinary
// query or row — it charges one pagination cursor instance and pagination
// cursor rows equal to the cursor's scope — while each successful one-row
// fetchPage charges exactly one query and one row and no pagination counter:
//
//	creation delta [0,0,1,1]  (queries, queryRows, paginationCursors,
//	                           paginationCursorRows; scope = 1 row)
//	one-row fetch delta [1,1,0,0]
//
// The standard Database.Cursor is the separate control (creation charges no
// query; each fetch one query, its rows, and the shared fetch-call counter).
func TestPaginationCursorG2Accounting(t *testing.T) {
	for _, profile := range []string{"default", "strict-sync"} {
		t.Run(profile, func(t *testing.T) {
			program, err := CompileAnonymousWithOptions(`
insert new Account(Name = 'G2 accounting probe');
Integer q0 = Limits.getQueries();
Integer r0 = Limits.getQueryRows();
Integer c0 = Limits.getApexPaginationCursors();
Integer p0 = Limits.getApexPaginationCursorRows();
Database.PaginationCursor cursor = Database.getPaginationCursor('SELECT Id FROM Account WHERE Name = ''G2 accounting probe''');
Integer createQ = Limits.getQueries() - q0;
Integer createR = Limits.getQueryRows() - r0;
Integer createC = Limits.getApexPaginationCursors() - c0;
Integer createP = Limits.getApexPaginationCursorRows() - p0;
Integer q1 = Limits.getQueries();
Integer r1 = Limits.getQueryRows();
Integer c1 = Limits.getApexPaginationCursors();
Integer p1 = Limits.getApexPaginationCursorRows();
Database.CursorFetchResult page = cursor.fetchPage(0, 1);
System.assertEquals(1, page.getRecords().size(), 'page size');
Integer fetchQ = Limits.getQueries() - q1;
Integer fetchR = Limits.getQueryRows() - r1;
Integer fetchC = Limits.getApexPaginationCursors() - c1;
Integer fetchP = Limits.getApexPaginationCursorRows() - p1;
System.assertEquals(0, createQ, 'creation queries');
System.assertEquals(0, createR, 'creation query rows');
System.assertEquals(1, createC, 'creation pagination cursors');
System.assertEquals(1, createP, 'creation pagination cursor rows (scope)');
System.assertEquals(1, fetchQ, 'fetchPage queries');
System.assertEquals(1, fetchR, 'fetchPage query rows');
System.assertEquals(0, fetchC, 'fetchPage pagination cursors');
System.assertEquals(0, fetchP, 'fetchPage pagination cursor rows');
`, CompileOptions{APIVersion: "67.0"})
			if err != nil {
				t.Fatal(err)
			}
			machine := New(nil)
			org := testDataOrg()
			machine.SetOrg(&org)
			if profile == "strict-sync" {
				machine.SetLimitMode(LimitModeStrict)
				caps, _ := LimitCapsForProfile(profile)
				machine.SetLimitCaps(caps)
			}
			if _, err := machine.Execute(program); err != nil {
				t.Fatal(err)
			}
		})
	}
}
