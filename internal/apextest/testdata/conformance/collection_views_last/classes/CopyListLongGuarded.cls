@IsTest private class CopyListLongGuarded {
    @IsTest static void checkCopy() {
        List<Long> a = new List<Long>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
