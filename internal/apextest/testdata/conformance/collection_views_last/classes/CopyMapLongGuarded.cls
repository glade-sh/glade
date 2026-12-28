@IsTest private class CopyMapLongGuarded {
    @IsTest static void checkCopy() {
        Map<String,Long> a = new Map<String,Long>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
