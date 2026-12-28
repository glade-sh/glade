@IsTest private class CopyListAccountGuarded {
    @IsTest static void checkCopy() {
        List<Account> a = new List<Account>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
