@IsTest
private class ApprovalLookupSetupTest {
    @TestSetup static void seed() {
        String observation = ApprovalLookup.submit('First', null, null, true);
        insert new Account(Name='Setup observation', Description=observation);
        insert new Account(Name='Submit during test');
    }

    @IsTest static void submitSetupRecord() {
        Account target = [SELECT Id FROM Account WHERE Name='Submit during test'];
        String observation = ApprovalLookup.submitInserted(target.Id, null, null, true);
        System.assert(false, 'APPROVAL_ROW|' + observation);
    }

    @IsTest static void setupResult() {
        Account receipt = [SELECT Description FROM Account WHERE Name='Setup observation'];
        System.assert(false, 'APPROVAL_ROW|' + receipt.Description);
    }
}
