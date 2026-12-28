@IsTest private class CopyListIntegerGuarded {
    @IsTest static void checkCopy() {
        List<Integer> a = new List<Integer>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
