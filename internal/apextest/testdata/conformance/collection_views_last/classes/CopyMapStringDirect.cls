@IsTest private class CopyMapStringDirect {
    @IsTest static void checkCopy() {
        Map<String,String> a = new Map<String,String>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
