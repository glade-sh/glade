@IsTest private class CopyMapIdGuarded {
    @IsTest static void checkCopy() {
        Map<String,Id> a = new Map<String,Id>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
