@IsTest private class CopyMapBoxDirect {
    private class Box {}
    @IsTest static void checkCopy() {
        Map<String,Box> a = new Map<String,Box>();
        a.deepClone();
        System.assert(a.isEmpty());
    }
}
