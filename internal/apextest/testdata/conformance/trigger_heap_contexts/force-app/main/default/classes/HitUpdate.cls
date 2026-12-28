@IsTest private class HitUpdate {
    @IsTest static void toNull1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='toNull';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controltoNull() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='toNull';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void toNull1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='toNull';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void toNull200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='toNull';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void toNull200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='toNull';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void shortSite1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site='site'; }
        HitSeen.startHeap=start;
        HitSeen.kind='shortSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlshortSite() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site='site'; }
        HitSeen.startHeap=start;
        HitSeen.kind='shortSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void shortSite1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; for(Account a:rows) { a.Site='site'; }
        HitSeen.startHeap=start;
        HitSeen.kind='shortSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void shortSite200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; for(Account a:rows) { a.Site='site'; }
        HitSeen.startHeap=start;
        HitSeen.kind='shortSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void shortSite200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; for(Account a:rows) { a.Site='site'; }
        HitSeen.startHeap=start;
        HitSeen.kind='shortSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void longSite1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site='s'.repeat(100); }
        HitSeen.startHeap=start;
        HitSeen.kind='longSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controllongSite() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.Site='s'.repeat(100); }
        HitSeen.startHeap=start;
        HitSeen.kind='longSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void longSite1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; for(Account a:rows) { a.Site='s'.repeat(100); }
        HitSeen.startHeap=start;
        HitSeen.kind='longSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void longSite200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; for(Account a:rows) { a.Site='s'.repeat(100); }
        HitSeen.startHeap=start;
        HitSeen.kind='longSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void longSite200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; for(Account a:rows) { a.Site='s'.repeat(100); }
        HitSeen.startHeap=start;
        HitSeen.kind='longSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void number1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.NumberOfEmployees=7; }
        HitSeen.startHeap=start;
        HitSeen.kind='number';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlnumber() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; for(Account a:rows) { a.NumberOfEmployees=7; }
        HitSeen.startHeap=start;
        HitSeen.kind='number';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void number1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; for(Account a:rows) { a.NumberOfEmployees=7; }
        HitSeen.startHeap=start;
        HitSeen.kind='number';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void number200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; for(Account a:rows) { a.NumberOfEmployees=7; }
        HitSeen.startHeap=start;
        HitSeen.kind='number';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void number200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; for(Account a:rows) { a.NumberOfEmployees=7; }
        HitSeen.startHeap=start;
        HitSeen.kind='number';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void noChange1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; 
        HitSeen.startHeap=start;
        HitSeen.kind='noChange';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlnoChange() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; 
        HitSeen.startHeap=start;
        HitSeen.kind='noChange';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void noChange1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; 
        HitSeen.startHeap=start;
        HitSeen.kind='noChange';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void noChange200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; 
        HitSeen.startHeap=start;
        HitSeen.kind='noChange';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void noChange200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; 
        HitSeen.startHeap=start;
        HitSeen.kind='noChange';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void clearSite1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        for(Account a:rows) a.Site='initial'; insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='clearSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlclearSite() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        for(Account a:rows) a.Site='initial'; insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='clearSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void clearSite1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        for(Account a:rows) a.Site='initial'; insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='clearSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void clearSite200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        for(Account a:rows) a.Site='initial'; insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='clearSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void clearSite200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        for(Account a:rows) a.Site='initial'; insert rows; for(Account a:rows) { a.Site=null; }
        HitSeen.startHeap=start;
        HitSeen.kind='clearSite';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        update rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void flag1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='flag';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlflag() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='flag';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void flag1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='flag';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void flag200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='flag';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void flag200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='flag';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void bare1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='bare';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlbare() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='bare';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void bare1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='bare';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void bare200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='bare';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void bare200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='bare';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        insert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
}
