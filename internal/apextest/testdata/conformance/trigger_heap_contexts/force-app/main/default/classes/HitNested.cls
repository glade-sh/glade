@IsTest private class HitNested {
    @IsTest static void nested1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nested';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nested1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nested';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nested200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nested';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nested200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nested';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlnested() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nested';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(4,HitSeen.figures.size()); System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
}
