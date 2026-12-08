@IsTest
private with sharing class G2pCursorTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    with sharing class Cursors {
        Database.Cursor open(List<Id> accountIds) {
            return Database.getCursor('SELECT Id FROM Contact WHERE AccountId IN :accountIds ORDER BY FirstName');
        }
    }

    static Map<String, Object> read(Database.Cursor c, Map<Id, String> names) {
        Map<String, Object> row = new Map<String, Object>();
        Integer n = c.getNumRecords();
        row.put('numRecords', n);
        row.put('fetched', n == 0 ? new List<String>() : G2pFix.labels(c.fetch(0, n), names));
        return row;
    }

    @IsTest static void cursorRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        User viewer = G2pFix.user('G2p Reader');
        Cursors k = new Cursors();
        Map<String, Object> obs = new Map<String, Object>();
        Database.Cursor beforeGrant;
        System.runAs(viewer) {
            beforeGrant = k.open(s.accountIds);
            obs.put('unsharedFresh', read(k.open(s.accountIds), s.names));
        }
        AccountShare share = G2pFix.grant(s.parent, viewer.Id, 'Read');
        Database.Cursor duringGrant;
        System.runAs(viewer) {
            obs.put('openedBeforeGrantReadDuring', read(beforeGrant, s.names));
            duringGrant = k.open(s.accountIds);
            obs.put('sharedFresh', read(k.open(s.accountIds), s.names));
        }
        delete share;
        System.runAs(viewer) {
            obs.put('openedDuringGrantReadAfterRevoke', read(duringGrant, s.names));
            obs.put('revokedFresh', read(k.open(s.accountIds), s.names));
        }
        G2pFix.report('cursorRows', obs);
    }
}
