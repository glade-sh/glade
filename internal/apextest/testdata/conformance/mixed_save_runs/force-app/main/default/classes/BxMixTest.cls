@IsTest private class BxMixTest {
    static List<SObject> make() {
        List<SObject> l = new List<SObject>{ new Bx_P__c(Name = 'p0'), new Bx_P__c(Name = 'p1'), new Account(Name = 'a0'), new Account(Name = 'a1'), new Bx_P__c(Name = 'p2'), new Bx_P__c(Name = 'p3') };
        return l;
    }
    static void run(String op, String spot, Boolean all) {
        List<SObject> l = make();
        if (op != 'insert') insert l;
        Bx.clearBad();
        if (spot != 'none') { if (spot.startsWith('after ')) { Bx.badA.add(spot.right(2)); } else { Bx.badB.add(spot.right(2)); } }
        Bx.step(spot, op, l, all);
        Bx.clearBad();
        if (op != 'insert') delete l;
    }
    static void both(String op, List<String> wheres) { for (String w : wheres) { run(op, w, true); run(op, w, false); } Bx.done(); }
    @IsTest static void updateBefore() { both('update', new List<String>{'none', 'p0', 'a0', 'p3'}); }
    @IsTest static void updateAfter() { both('update', new List<String>{'after p0', 'after a1', 'after p2'}); }
    @IsTest static void insertBefore() { both('insert', new List<String>{'p0', 'a0', 'p3', 'after p0'}); }
    @IsTest static void deleteBefore() { both('delete', new List<String>{'none', 'p0', 'a0', 'after p0'}); }
}
