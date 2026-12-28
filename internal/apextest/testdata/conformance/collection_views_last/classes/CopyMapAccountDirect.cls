@IsTest private class CopyMapAccountDirect {
    @IsTest static void checkCopy() {
        Map<String,Account> a = new Map<String,Account>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
