@IsTest private class CopyMapDoubleGuarded {
    @IsTest static void checkCopy() {
        Map<String,Double> a = new Map<String,Double>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
