@IsTest private class HitViews {
    @IsTest static void mineinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlmineinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void mineinsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void mineinsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void mineinsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void mineupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlmineupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void mineupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void mineupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void mineupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='mine';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlfirstRowinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void firstRowinsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowinsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowinsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlfirstRowupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void firstRowupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void firstRowupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='firstRow';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controloldMapinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void oldMapinsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapinsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapinsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controloldMapupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void oldMapupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void oldMapupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='oldMap';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlhandlerinsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void handlerinsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerinsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerinsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlhandlerupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void handlerupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void handlerupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='handler';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retaininsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlretaininsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void retaininsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retaininsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retaininsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retainupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlretainupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void retainupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retainupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void retainupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='retain';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothinginsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlnothinginsert1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void nothinginsert1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothinginsert200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothinginsert200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothingupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlnothingupdate1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void nothingupdate1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothingupdate200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void nothingupdate200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='nothing';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
}
