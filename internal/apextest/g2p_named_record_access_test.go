package apextest

import "testing"

func TestNamedAccountContactRecordAccessRequiresCallerRead(t *testing.T) {
	runG2pVisibilityRegression(t, "NamedAccountContactReadTest", `
@IsTest
private with sharing class NamedAccountContactReadTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    @IsTest static void callerRead() {
        G2pFix.Seed rows = new G2pFix.Seed();
        User caller = G2pFix.user('G2p Member');
        User named = G2pFix.user('G2p Reader');
        G2pFix.grant(rows.parent, caller.Id, 'Read');
        G2pFix.grant(rows.other, named.Id, 'Read');
        System.runAs(caller) {
            verifyAccess(named.Id, rows.parent, rows.other);
            verifyAccess(named.Id, rows.child, rows.elsewhere);
        }
    }

    static void verifyAccess(Id named, Id visible, Id hidden) {
        List<UserRecordAccess> readable = [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :named AND RecordId = :visible];
        System.assertEquals(1, readable.size());
        System.assertEquals(false, readable[0].HasReadAccess);
        List<UserRecordAccess> unreadable = [SELECT RecordId, HasReadAccess FROM UserRecordAccess WHERE UserId = :named AND RecordId = :hidden];
        System.assertEquals(0, unreadable.size());
    }
}
`)
}
