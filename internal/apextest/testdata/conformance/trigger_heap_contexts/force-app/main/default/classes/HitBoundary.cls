@IsTest private class HitBoundary {
    @IsTest static void asUser1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='asUser';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        System.runAs(new User(Id=UserInfo.getUserId())) { insert rows; } System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlasUser() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='asUser';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        System.runAs(new User(Id=UserInfo.getUserId())) { insert rows; } System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void asUser1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='asUser';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        System.runAs(new User(Id=UserInfo.getUserId())) { insert rows; } System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void asUser200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='asUser';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        System.runAs(new User(Id=UserInfo.getUserId())) { insert rows; } System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void asUser200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='asUser';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        System.runAs(new User(Id=UserInfo.getUserId())) { insert rows; } System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void fresh1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='fresh';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Test.startTest(); insert rows; Test.stopTest(); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlfresh() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='fresh';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Test.startTest(); insert rows; Test.stopTest(); System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void fresh1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='fresh';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Test.startTest(); insert rows; Test.stopTest(); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void fresh200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='fresh';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Test.startTest(); insert rows; Test.stopTest(); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void fresh200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='fresh';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Test.startTest(); insert rows; Test.stopTest(); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void db1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='db';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controldb() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='db';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows); System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void db1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='db';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void db200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='db';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void db200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='db';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void partial1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='partial';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows,false); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlpartial() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='partial';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows,false); System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void partial1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='partial';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows,false); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void partial200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='partial';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows,false); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void partial200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='partial';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        Database.insert(rows,false); System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upNew1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='upNew';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlupNew() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='upNew';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void upNew1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='upNew';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upNew200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        
        HitSeen.startHeap=start;
        HitSeen.kind='upNew';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upNew200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        
        HitSeen.startHeap=start;
        HitSeen.kind='upNew';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upKnown1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='upKnown';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlupKnown() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='upKnown';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void upKnown1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='upKnown';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upKnown200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='upKnown';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void upKnown200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='upKnown';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        upsert rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void removeRows1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='removeRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        delete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlremoveRows() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='removeRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        delete rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void removeRows1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='removeRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        delete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void removeRows200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='removeRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        delete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void removeRows200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows;
        HitSeen.startHeap=start;
        HitSeen.kind='removeRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        delete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void restoreRows1none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; delete rows;
        HitSeen.startHeap=start;
        HitSeen.kind='restoreRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        undelete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void controlrestoreRows() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'none');
        insert rows; delete rows;
        HitSeen.startHeap=start;
        HitSeen.kind='restoreRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        undelete rows; System.assertEquals(1,rows.size()); System.assertNotEquals(null,rows[0].Id);
    }
    @IsTest static void restoreRows1own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(1,'own');
        insert rows; delete rows;
        HitSeen.startHeap=start;
        HitSeen.kind='restoreRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        undelete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void restoreRows200none() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'none');
        insert rows; delete rows;
        HitSeen.startHeap=start;
        HitSeen.kind='restoreRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        undelete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
    @IsTest static void restoreRows200own() {
        Integer start=Limits.getHeapSize();
        List<Account> rows=HitRows.make(200,'own');
        insert rows; delete rows;
        HitSeen.startHeap=start;
        HitSeen.kind='restoreRows';
        HitSeen.active=true;
        HitSeen.beforeSave=Limits.getHeapSize();
        undelete rows; System.assert(false,HitSeen.report(Limits.getHeapSize()));
    }
}
