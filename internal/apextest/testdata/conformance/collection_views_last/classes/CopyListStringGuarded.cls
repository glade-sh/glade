@IsTest private class CopyListStringGuarded {
    @IsTest static void checkCopy() {
        List<String> a = new List<String>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
