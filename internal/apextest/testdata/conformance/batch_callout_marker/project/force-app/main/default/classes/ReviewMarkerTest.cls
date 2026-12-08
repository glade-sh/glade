@IsTest private class ReviewMarkerTest {
    @IsTest static void customMarker() {
        Account row = new Account(Name = 'Review marker test');
        insert row;
        Test.startTest();
        Database.executeBatch(new ReviewMarkerBatch(row.Id));
        Test.stopTest();
        row = [SELECT Description FROM Account WHERE Id = :row.Id];
        System.assert(false, 'MARKER_CAPS|' + row.Description);
    }
}
