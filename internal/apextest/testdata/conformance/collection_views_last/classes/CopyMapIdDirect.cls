@IsTest private class CopyMapIdDirect {
    @IsTest static void checkCopy() {
        Map<String,Id> a = new Map<String,Id>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
