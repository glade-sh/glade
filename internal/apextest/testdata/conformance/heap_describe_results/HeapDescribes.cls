@IsTest
private class HeapDescribes {
    @IsTest static void emptyCaseX() {

        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void fieldTwice() {

        Integer before = Limits.getHeapSize();
        Schema.DescribeFieldResult d1 = Account.Name.getDescribe();
        Integer h1 = Limits.getHeapSize();
        Schema.DescribeFieldResult d2 = Account.Name.getDescribe();
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void fieldAlias() {

        Integer before = Limits.getHeapSize();
        Schema.DescribeFieldResult d1 = Account.Name.getDescribe();
        Integer h1 = Limits.getHeapSize();
        Schema.DescribeFieldResult d2 = d1;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after);
    }

    @IsTest static void types0XXXX() {
        Schema.DescribeSObjectResult d = Account.SObjectType.getDescribe();
        Integer before = Limits.getHeapSize();
        List<Schema.RecordTypeInfo> r = d.getRecordTypeInfos();
        Integer h1 = Limits.getHeapSize();
        r = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + d.getRecordTypeInfos().size());
    }

    @IsTest static void types1XXXX() {
        Schema.DescribeSObjectResult d = HeapSingle__c.SObjectType.getDescribe();
        Integer before = Limits.getHeapSize();
        List<Schema.RecordTypeInfo> r = d.getRecordTypeInfos();
        Integer h1 = Limits.getHeapSize();
        r = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + d.getRecordTypeInfos().size());
    }

    @IsTest static void types2XXXX() {
        Schema.DescribeSObjectResult d = HeapDouble__c.SObjectType.getDescribe();
        Integer before = Limits.getHeapSize();
        List<Schema.RecordTypeInfo> r = d.getRecordTypeInfos();
        Integer h1 = Limits.getHeapSize();
        r = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + after + '|' + d.getRecordTypeInfos().size());
    }

    @IsTest static void passCheckX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);




    }
}
