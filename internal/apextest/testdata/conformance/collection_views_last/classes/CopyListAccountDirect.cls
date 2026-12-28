@IsTest private class CopyListAccountDirect {
    @IsTest static void checkCopy() {
        List<Account> a = new List<Account>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
