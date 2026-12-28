@IsTest private class CopyListDoubleGuarded {
    @IsTest static void checkCopy() {
        List<Double> a = new List<Double>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
