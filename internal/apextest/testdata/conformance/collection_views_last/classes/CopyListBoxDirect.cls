@IsTest private class CopyListBoxDirect {
    private class Box {}
    @IsTest static void checkCopy() {
        List<Box> a = new List<Box>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
