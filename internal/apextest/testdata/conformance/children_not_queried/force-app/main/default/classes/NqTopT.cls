@IsTest
private class NqTopT {
    @IsTest
    static void madeWithId() {
        NqTop__c a = new NqTop__c(Id = Nq.storedTop().Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void newSObject() {
        NqTop__c a = (NqTop__c) NqTop__c.SObjectType.newSObject(Nq.storedTop().Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queried() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedClone() {
        Id p = Nq.storedTop().Id;
        List<NqTop__c> found = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        NqTop__c a = found[0].clone(true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedCloneDeep() {
        Id p = Nq.storedTop().Id;
        List<NqTop__c> found = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        NqTop__c a = found[0].clone(true, true, true, true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedCloneWithoutId() {
        Id p = Nq.storedTop().Id;
        List<NqTop__c> found = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        NqTop__c a = found[0].clone(false);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedDeepClone() {
        Id p = Nq.storedTop().Id;
        List<NqTop__c> found = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        NqTop__c a = found.deepClone(true)[0];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void madeCloneWithId() {
        NqTop__c a = Nq.storedTop().clone(true);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void inserted() {
        NqTop__c a = Nq.storedTop();
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void insertedThenUpdated() {
        NqTop__c a = Nq.storedTop();
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void queriedThenUpdated() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedNew() {
        NqTop__c a = new NqTop__c(Name = 'p');
        upsert a;
        Nq.kids(a.Id);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedStored() {
        NqTop__c a = new NqTop__c(Id = Nq.storedTop().Id, Name = 'q');
        upsert a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void upsertedAfterQuery() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        upsert a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void fromJsonWithId() {
        NqTop__c a = (NqTop__c) JSON.deserialize('{"attributes":{"type":"NqTop__c"},"Id":"' + Nq.storedTop().Id + '"}', NqTop__c.class);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void fromJsonOfQueried() {
        Id p = Nq.storedTop().Id;
        NqTop__c found = [SELECT Id, Name FROM NqTop__c WHERE Id = :p];
        NqTop__c a = (NqTop__c) JSON.deserialize(JSON.serialize(found), NqTop__c.class);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryThenMore() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, (SELECT Id FROM Kids__r) FROM NqTop__c WHERE Id = :p];
        Nq.kids(p);
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryOfOthers() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, (SELECT Id FROM Kids__r WHERE Name = 'none') FROM NqTop__c WHERE Id = :p];
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void subqueryThenUpdated() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Name, (SELECT Id FROM Kids__r) FROM NqTop__c WHERE Id = :p];
        a.Name = 'q';
        update a;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void parentOfAChild() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Up__r.Id FROM NqKid__c WHERE Up__c = :p LIMIT 1].Up__r;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void parentOfAChildWithName() {
        Id p = Nq.storedTop().Id;
        NqTop__c a = [SELECT Id, Up__r.Name FROM NqKid__c WHERE Up__c = :p LIMIT 1].Up__r;
        System.assert(false, 'ROWS' + Nq.reads('record', a));
    }
    @IsTest
    static void triggerUpdate() {
        NqTop__c a = Nq.storedTop();
        Nq.watched = true;
        update a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerUpdateMadeWithId() {
        NqTop__c a = new NqTop__c(Id = Nq.storedTop().Id, Name = 'q');
        Nq.watched = true;
        update a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerDelete() {
        NqTop__c a = Nq.storedTop();
        Nq.watched = true;
        delete a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerUndelete() {
        NqTop__c a = Nq.storedTop();
        delete a;
        Nq.watched = true;
        undelete a;
        System.assert(false, 'ROWS' + Nq.seen);
    }
    @IsTest
    static void triggerInsert() {
        Nq.watched = true;
        insert new NqTop__c(Name = 'p');
        System.assert(false, 'ROWS' + Nq.seen);
    }
}
