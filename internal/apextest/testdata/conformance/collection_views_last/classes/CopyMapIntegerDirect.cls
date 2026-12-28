@IsTest private class CopyMapIntegerDirect {
    @IsTest static void checkCopy() {
        Map<String,Integer> a = new Map<String,Integer>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
