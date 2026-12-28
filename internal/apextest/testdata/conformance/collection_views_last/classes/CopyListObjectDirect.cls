@IsTest private class CopyListObjectDirect {
    @IsTest static void checkCopy() {
        List<Object> a = new List<Object>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
