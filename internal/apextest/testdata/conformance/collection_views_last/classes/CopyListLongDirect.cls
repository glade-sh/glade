@IsTest private class CopyListLongDirect {
    @IsTest static void checkCopy() {
        List<Long> a = new List<Long>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
