@IsTest private class CopyMapLongDirect {
    @IsTest static void checkCopy() {
        Map<String,Long> a = new Map<String,Long>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
