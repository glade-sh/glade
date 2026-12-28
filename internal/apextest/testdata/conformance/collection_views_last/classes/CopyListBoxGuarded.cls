@IsTest private class CopyListBoxGuarded {
    private class Box {}
    @IsTest static void checkCopy() {
        List<Box> a = new List<Box>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
