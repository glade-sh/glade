@IsTest private class CopyListIdDirect {
    @IsTest static void checkCopy() {
        List<Id> a = new List<Id>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
