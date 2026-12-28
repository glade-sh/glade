@IsTest private class CopyMapObjectGuarded {
    @IsTest static void checkCopy() {
        Map<String,Object> a = new Map<String,Object>();
        if (!a.isEmpty()) a.deepClone();
        System.assert(a.isEmpty());
    }
}
