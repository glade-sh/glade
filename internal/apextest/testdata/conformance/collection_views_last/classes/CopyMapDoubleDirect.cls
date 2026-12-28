@IsTest private class CopyMapDoubleDirect {
    @IsTest static void checkCopy() {
        Map<String,Double> a = new Map<String,Double>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
