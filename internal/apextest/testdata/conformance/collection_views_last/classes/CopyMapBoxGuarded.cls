@IsTest private class CopyMapBoxGuarded {
    private class Box {}
    @IsTest static void checkCopy() {
        Map<String,Box> a = new Map<String,Box>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
