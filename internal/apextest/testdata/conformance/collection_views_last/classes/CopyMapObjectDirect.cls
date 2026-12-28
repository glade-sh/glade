@IsTest private class CopyMapObjectDirect {
    @IsTest static void checkCopy() {
        Map<String,Object> a = new Map<String,Object>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
