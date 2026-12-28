@IsTest private class CheckTables {
    @IsTest static void distinctTables() {
        Database.SaveResult a = Database.insert(new GladeRtObj__c(Name='local'),false);
        System.assertEquals(false,a.isSuccess());
        System.assertEquals('local only',a.getErrors()[0].getMessage());
        insert new gladens004__GladeRtObj__c(Name='other');
    }
}
