@IsTest private class CopyListObjectGuarded {
    @IsTest static void checkCopy() {
        List<Object> a = new List<Object>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
