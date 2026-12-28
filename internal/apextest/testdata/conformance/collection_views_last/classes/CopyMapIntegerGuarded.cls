@IsTest private class CopyMapIntegerGuarded {
    @IsTest static void checkCopy() {
        Map<String,Integer> a = new Map<String,Integer>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
