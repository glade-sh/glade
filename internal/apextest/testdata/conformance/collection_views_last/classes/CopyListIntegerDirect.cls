@IsTest private class CopyListIntegerDirect {
    @IsTest static void checkCopy() {
        List<Integer> a = new List<Integer>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
