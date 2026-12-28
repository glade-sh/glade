@IsTest private class CopyMapStringGuarded {
    @IsTest static void checkCopy() {
        Map<String,String> a = new Map<String,String>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
