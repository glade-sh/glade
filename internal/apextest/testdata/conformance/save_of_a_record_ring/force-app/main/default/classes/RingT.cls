@IsTest
private class RingT {
    @IsTest
    static void updateOne() {
        Ring.two();
        String r = 'done';
        try {
            update Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateBoth() {
        Ring.two();
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updatePartial() {
        Ring.two();
        String r = 'done';
        try {
            r = Ring.errors(Database.update(new List<Account>{ Ring.a1, Ring.a2 }, false));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void upsertOne() {
        Ring.two();
        String r = 'done';
        try {
            upsert Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void upsertBoth() {
        Ring.two();
        String r = 'done';
        try {
            upsert new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void deleteOne() {
        Ring.two();
        String r = 'done';
        try {
            delete Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void deleteBoth() {
        Ring.two();
        String r = 'done';
        try {
            delete new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void undeleteBoth() {
        Ring.two();
        String r = 'done';
        try {
            delete new List<Account>{ Ring.a1, Ring.a2 };
            undelete new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertBothNew() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a2 = new Account(Name = 'two');
        Ring.a1.Parent = Ring.a2;
        Ring.a2.Parent = Ring.a1;
        String r = 'done';
        try {
            insert new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertBothNewPartial() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a2 = new Account(Name = 'two');
        Ring.a1.Parent = Ring.a2;
        Ring.a2.Parent = Ring.a1;
        String r = 'done';
        try {
            r = Ring.errors(Database.insert(new List<Account>{ Ring.a1, Ring.a2 }, false));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertOneNew() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a2 = new Account(Name = 'two');
        Ring.a1.Parent = Ring.a2;
        Ring.a2.Parent = Ring.a1;
        String r = 'done';
        try {
            insert Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertParentNewWithoutRing() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a1.Parent = new Account(Name = 'two');
        String r = 'done';
        try {
            insert Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertParentStoredWithoutRing() {
        Ring.stored();
        Ring.a3 = new Account(Name = 'three');
        Ring.a3.Parent = Ring.a1;
        String r = 'done';
        try {
            insert Ring.a3;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a3);
    }
    @IsTest
    static void insertClone() {
        Ring.two();
        Account c = Ring.a1.clone(false, true);
        String r = 'done';
        try {
            insert c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void insertCloneShallow() {
        Ring.two();
        Account c = Ring.a1.clone(false, false);
        String r = 'done';
        try {
            insert c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void updateClone() {
        Ring.two();
        Account c = Ring.a1.clone(true, true);
        String r = 'done';
        try {
            update c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void upsertClone() {
        Ring.two();
        Account c = Ring.a1.clone(false, true);
        String r = 'done';
        try {
            upsert c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void insertItself() {
        Account s = new Account(Name = 'three');
        s.Parent = s;
        String r = 'done';
        try {
            insert s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void insertItselfPartial() {
        Account s = new Account(Name = 'three');
        s.Parent = s;
        String r = 'done';
        try {
            r = Ring.errors(new List<Object>{ Database.insert(s, false) });
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void upsertItselfNew() {
        Account s = new Account(Name = 'three');
        s.Parent = s;
        String r = 'done';
        try {
            upsert s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void updateItself() {
        Account s = new Account(Name = 'three');
        insert s;
        s.Parent = s;
        String r = 'done';
        try {
            update s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void updateItselfById() {
        Account s = new Account(Name = 'three');
        insert s;
        s.ParentId = s.Id;
        String r = 'done';
        try {
            update s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void updateIds() {
        Ring.stored();
        Ring.a1.ParentId = Ring.a2.Id;
        Ring.a2.ParentId = Ring.a1.Id;
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateIdsPartial() {
        Ring.stored();
        Ring.a1.ParentId = Ring.a2.Id;
        Ring.a2.ParentId = Ring.a1.Id;
        String r = 'done';
        try {
            r = Ring.errors(Database.update(new List<Account>{ Ring.a1, Ring.a2 }, false));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateIdsOneByOne() {
        Ring.stored();
        Ring.a1.ParentId = Ring.a2.Id;
        Ring.a2.ParentId = Ring.a1.Id;
        update Ring.a1;
        String r = 'done';
        try {
            update Ring.a2;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a2);
    }
    @IsTest
    static void updateIdsAndRecords() {
        Ring.two();
        Ring.a1.ParentId = Ring.a2.Id;
        String r = 'done';
        try {
            update Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateThree() {
        Ring.three();
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2, Ring.a3 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateThreeIds() {
        Ring.stored();
        Ring.a3 = new Account(Name = 'three');
        insert Ring.a3;
        Ring.a1.ParentId = Ring.a2.Id;
        Ring.a2.ParentId = Ring.a3.Id;
        Ring.a3.ParentId = Ring.a1.Id;
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2, Ring.a3 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerSees() {
        Ring.two();
        Ring.act = 'see';
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerAddsAnError() {
        Ring.two();
        Ring.act = 'addError';
        String r = 'done';
        try {
            update Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerAddsAnErrorPartial() {
        Ring.two();
        Ring.act = 'addError';
        String r = 'done';
        try {
            r = Ring.errors(Database.update(new List<Account>{ Ring.a1, Ring.a2 }, false));
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerNamesItself() {
        Ring.stored();
        Ring.act = 'nameItself';
        String r = 'done';
        try {
            update Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerNamesItselfInsert() {
        Ring.act = 'nameItself';
        Ring.a1 = new Account(Name = 'one');
        String r = 'done';
        try {
            insert Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void triggerNamesEachOther() {
        Ring.stored();
        Ring.act = 'nameEachOther';
        String r = 'done';
        try {
            update new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void addErrorOutside() {
        Ring.two();
        String r = 'done';
        try {
            Ring.a1.addError('refused');
            r = Ring.a1.getErrors().size() + ' errors';
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void queriedThenNamed() {
        Ring.stored();
        Account q1 = [SELECT Id, Name, ParentId FROM Account WHERE Name = 'one'];
        Account q2 = [SELECT Id, Name, ParentId FROM Account WHERE Name = 'two'];
        q1.Parent = q2;
        q2.Parent = q1;
        String r = 'done';
        try {
            update new List<Account>{ q1, q2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, q1);
    }
}
