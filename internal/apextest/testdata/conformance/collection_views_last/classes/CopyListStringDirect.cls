@IsTest private class CopyListStringDirect {
    @IsTest static void checkCopy() {
        List<String> a = new List<String>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
