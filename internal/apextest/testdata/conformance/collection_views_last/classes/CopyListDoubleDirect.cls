@IsTest private class CopyListDoubleDirect {
    @IsTest static void checkCopy() {
        List<Double> a = new List<Double>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
