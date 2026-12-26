@IsTest
private class RingAsT {
    @IsTest
    static void insertClone() {
        Ring.two();
        Account c = Ring.a1.clone(false, true);
        String r = 'done';
        try {
            insert as system c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void insertCloneAsUser() {
        Ring.two();
        Account c = Ring.a1.clone(false, true);
        String r = 'done';
        try {
            insert as user c;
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
            insert as system c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, c);
    }
    @IsTest
    static void insertCloneShallowAsUser() {
        Ring.two();
        Account c = Ring.a1.clone(false, false);
        String r = 'done';
        try {
            insert as user c;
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
            insert as system s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void insertItselfAsUser() {
        Account s = new Account(Name = 'three');
        s.Parent = s;
        String r = 'done';
        try {
            insert as user s;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, s);
    }
    @IsTest
    static void insertBothNew() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a2 = new Account(Name = 'two');
        Ring.a1.Parent = Ring.a2;
        Ring.a2.Parent = Ring.a1;
        String r = 'done';
        try {
            insert as system new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertBothNewAsUser() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a2 = new Account(Name = 'two');
        Ring.a1.Parent = Ring.a2;
        Ring.a2.Parent = Ring.a1;
        String r = 'done';
        try {
            insert as user new List<Account>{ Ring.a1, Ring.a2 };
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
            insert as system Ring.a1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void insertParentNewWithoutRingAsUser() {
        Ring.a1 = new Account(Name = 'one');
        Ring.a1.Parent = new Account(Name = 'two');
        String r = 'done';
        try {
            insert as user Ring.a1;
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
            update as system new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
    @IsTest
    static void updateBothAsUser() {
        Ring.two();
        String r = 'done';
        try {
            update as user new List<Account>{ Ring.a1, Ring.a2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        Ring.done(r, Ring.a1);
    }
}
