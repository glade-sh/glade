@IsTest
private class NqAccountT {
    @IsTest
    static void madeWithId() {
        Account a = new Account(Id = Nq.stored().Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void newSObject() {
        Account a = (Account) Account.SObjectType.newSObject(Nq.stored().Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queried() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Name FROM Account WHERE Id = :p];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedClone() {
        Id p = Nq.stored().Id;
        List<Account> found = [SELECT Id, Name FROM Account WHERE Id = :p];
        Account a = found[0].clone(true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedCloneDeep() {
        Id p = Nq.stored().Id;
        List<Account> found = [SELECT Id, Name FROM Account WHERE Id = :p];
        Account a = found[0].clone(true, true, true, true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedCloneWithoutId() {
        Id p = Nq.stored().Id;
        List<Account> found = [SELECT Id, Name FROM Account WHERE Id = :p];
        Account a = found[0].clone(false);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedDeepClone() {
        Id p = Nq.stored().Id;
        List<Account> found = [SELECT Id, Name FROM Account WHERE Id = :p];
        Account a = found.deepClone(true)[0];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void madeCloneWithId() {
        Account a = Nq.stored().clone(true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void inserted() {
        Account a = Nq.stored();
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void insertedThenUpdated() {
        Account a = Nq.stored();
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedThenUpdated() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Name FROM Account WHERE Id = :p];
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedNew() {
        Account a = new Account(Name = 'p');
        upsert a;
        Nq.children(a.Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedStored() {
        Account a = new Account(Id = Nq.stored().Id, Name = 'q');
        upsert a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedAfterQuery() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Name FROM Account WHERE Id = :p];
        upsert a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void fromJsonWithId() {
        Account a = (Account) JSON.deserialize('{"attributes":{"type":"Account"},"Id":"' + Nq.stored().Id + '"}', Account.class);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void fromJsonOfQueried() {
        Id p = Nq.stored().Id;
        Account found = [SELECT Id, Name FROM Account WHERE Id = :p];
        Account a = (Account) JSON.deserialize(JSON.serialize(found), Account.class);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryThenMore() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = :p];
        Nq.children(p);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryOfOthers() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, (SELECT Id FROM Contacts WHERE LastName = 'none') FROM Account WHERE Id = :p];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryThenUpdated() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Name, (SELECT Id FROM Contacts) FROM Account WHERE Id = :p];
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void parentOfAChild() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Account.Id FROM Contact WHERE AccountId = :p LIMIT 1].Account;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void parentOfAChildWithName() {
        Id p = Nq.stored().Id;
        Account a = [SELECT Id, Account.Name FROM Contact WHERE AccountId = :p LIMIT 1].Account;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void triggerUpdate() {
        Account a = Nq.stored();
        Nq.watched = true;
        update a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerUpdateMadeWithId() {
        Account a = new Account(Id = Nq.stored().Id, Name = 'q');
        Nq.watched = true;
        update a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerDelete() {
        Account a = Nq.stored();
        Nq.watched = true;
        delete a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerUndelete() {
        Account a = Nq.stored();
        delete a;
        Nq.watched = true;
        undelete a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerInsert() {
        Nq.watched = true;
        insert new Account(Name = 'p');
        System.assert(false, 'ROWS' + Nq.seen);
    }
}
