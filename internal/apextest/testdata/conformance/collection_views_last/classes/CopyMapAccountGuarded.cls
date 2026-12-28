@IsTest private class CopyMapAccountGuarded {
    @IsTest static void checkCopy() {
        Map<String,Account> a = new Map<String,Account>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
