@IsTest
private class HeapLicense {
    @IsTest static void emptyCase() {

        Integer before = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after);
    }

    @IsTest static void allRowsXX() {

        Integer before = Limits.getHeapSize();
        List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet];
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + p.size());
    }

    @IsTest static void profileXX() {

        Integer before = Limits.getHeapSize();
        List<PermissionSet> p = [SELECT Id, License.Name FROM PermissionSet WHERE Profile.Name = 'Standard User'];
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + after + '|' + p.size());
    }

    @IsTest static void passCheck() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);


    }
}
