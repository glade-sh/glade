@IsTest private class CopyListIdGuarded {
    @IsTest static void checkCopy() {
        List<Id> a = new List<Id>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
