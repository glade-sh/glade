@IsTest
private class GdDefault {
    @IsTest static void defaultDouble() {
        insert new List<GdRecord__c>{new GdRecord__c(Name='First', Gate__c=true), new GdRecord__c(Name='Second', Gate__c=false)};
    }
    @IsTest static void defaultInsert() {
        insert new GdRecord__c(Name='Only', Gate__c=true);
    }
    @IsTest static void defaultUpdate() {
        GdRecord__c row = new GdRecord__c(Name='Seed');
        insert row;
        update new GdRecord__c(Id=row.Id, Gate__c=true);
    }
    @IsTest static void defaultUpsert() {
        GdRecord__c row = new GdRecord__c(Name='Seed');
        insert row;
        GdRecord__c change = new GdRecord__c(Id=row.Id, Gate__c=true);
        upsert change;
    }
    @IsTest static void nameOnly() {
        GdRecord__c row = new GdRecord__c(Name='Allowed');
        insert row;
        System.assertNotEquals(null, row.Id);
    }
}
