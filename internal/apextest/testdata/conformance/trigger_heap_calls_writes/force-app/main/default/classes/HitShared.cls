public with sharing class HitShared { public static String run(Integer n,String text) { Integer start = Limits.getHeapSize();
        List<Account> rows = HitRows.make(n, text);
        HitSeen.startHeap=start;
        HitSeen.active=true;
        Integer b=Limits.getHeapSize();
        insert rows;
        Integer a=Limits.getHeapSize();
        return HitSeen.report(b,a); } }
