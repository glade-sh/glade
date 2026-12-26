@IsTest
private class ParTriggerT {
    static void done() {
        System.assert(false, 'ROWS\n' + String.join(ParSeen.rows, '\n'));
    }
    @IsTest
    static void lifeOfAccount() {
        Account up = new Account(Name = 'up');
        insert up;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void lifeOfAccountWithOwner() {
        Account up = new Account(Name = 'up');
        insert up;
        Account x = new Account(Name = 'one', ParentId = up.Id, OwnerId = UserInfo.getUserId());
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void lifeOfContact() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact boss = new Contact(LastName = 'boss');
        insert boss;
        Contact x = new Contact(LastName = 'one', AccountId = up.Id, ReportsToId = boss.Id, OwnerId = UserInfo.getUserId());
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void lifeOfCase() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact who = new Contact(LastName = 'who', AccountId = up.Id);
        insert who;
        Case x = new Case(Subject = 'one', AccountId = up.Id, ContactId = who.Id, OwnerId = UserInfo.getUserId());
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void lifeOfOpportunity() {
        Account up = new Account(Name = 'up');
        insert up;
        Opportunity x = new Opportunity(Name = 'one', AccountId = up.Id, StageName = 'Prospecting', CloseDate = Date.newInstance(2026, 1, 1), OwnerId = UserInfo.getUserId());
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void lifeOfChild() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__c = up.Id, Master__c = top.Id, RecordTypeId = Child__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Kind').getRecordTypeId());
        ParSeen.active = true;
        insert x;
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x));
        update x;
        ParSeen.rows.add('caller after update: ' + ParRead.all(x));
        delete x;
        ParSeen.rows.add('caller after delete: ' + ParRead.all(x));
        undelete x;
        ParSeen.rows.add('caller after undelete: ' + ParRead.all(x));
        done();
    }
    @IsTest
    static void childByExternalId() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__r = new Upper__c(Key__c = 'k'), Master__r = new Upper__c(Key__c = 't'));
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void childByWholeParent() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__r = up, Master__c = top.Id);
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void childByWholeParentAndId() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__r = up, Up__c = up.Id, Master__c = top.Id);
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void contactByWholeParent() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact x = new Contact(LastName = 'one', Account = up);
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void contactByWholeParentAndId() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact x = new Contact(LastName = 'one', Account = up, AccountId = up.Id);
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void contactByNewParentAndId() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact x = new Contact(LastName = 'one', Account = new Account(Name = 'made'), AccountId = up.Id);
        ParSeen.active = true;
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.rows.add('caller after insert: ' + ParRead.all(x) + ', fields ' + new List<String>(x.getPopulatedFieldsAsMap().keySet()));
        done();
    }
    @IsTest
    static void assignParentOnInsert() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        ParSeen.active = true;
        ParSeen.act = 'assign parent';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void assignParentOnUpdate() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        insert x;
        ParSeen.active = true;
        ParSeen.act = 'assign parent';
        try {
            update x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void assignIdOnInsert() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        ParSeen.active = true;
        ParSeen.act = 'assign Id';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void assignIdOnUpdate() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        insert x;
        ParSeen.active = true;
        ParSeen.act = 'assign Id';
        try {
            update x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void assignBothOnInsert() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        ParSeen.active = true;
        ParSeen.act = 'assign both';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void assignBothOnUpdate() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.given = [SELECT Id, Name FROM Account WHERE Id = :other.Id];
        insert x;
        ParSeen.active = true;
        ParSeen.act = 'assign both';
        try {
            update x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('caller: ' + ParRead.one(x, 'Parent'));
        ParSeen.rows.add('stored: ' + [SELECT Parent.Name FROM Account WHERE Id = :x.Id].Parent.Name + ', and the given one ' + [SELECT Name FROM Account WHERE Id = :other.Id].Name);
        done();
    }
    @IsTest
    static void decideAccount() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.active = true;
        ParSeen.act = 'decide';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('stored: ' + [SELECT Site FROM Account WHERE Id = :x.Id].Site);
        ParSeen.active = true;
        update x;
        ParSeen.active = false;
        ParSeen.rows.add('stored after update: ' + [SELECT Site FROM Account WHERE Id = :x.Id].Site);
        done();
    }
    @IsTest
    static void decideContact() {
        Account up = new Account(Name = 'up');
        insert up;
        Contact x = new Contact(LastName = 'one', AccountId = up.Id);
        ParSeen.active = true;
        ParSeen.act = 'decide';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('stored: ' + [SELECT Title FROM Contact WHERE Id = :x.Id].Title);
        ParSeen.active = true;
        update x;
        ParSeen.active = false;
        ParSeen.rows.add('stored after update: ' + [SELECT Title FROM Contact WHERE Id = :x.Id].Title);
        done();
    }
    @IsTest
    static void decideChild() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__c = up.Id, Master__c = top.Id, RecordTypeId = Child__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Kind').getRecordTypeId());
        ParSeen.active = true;
        ParSeen.act = 'decide';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('stored: ' + [SELECT Text__c FROM Child__c WHERE Id = :x.Id].Text__c);
        ParSeen.active = true;
        update x;
        ParSeen.active = false;
        ParSeen.rows.add('stored after update: ' + [SELECT Text__c FROM Child__c WHERE Id = :x.Id].Text__c);
        done();
    }
    @IsTest
    static void keptFromTrigger() {
        Account up = new Account(Name = 'up');
        insert up;
        Account other = new Account(Name = 'other');
        insert other;
        Account x = new Account(Name = 'one', ParentId = up.Id);
        ParSeen.active = true;
        ParSeen.act = 'keep';
        try {
            insert x;
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        ParSeen.rows.add('kept, read by the caller: ' + ParRead.all(ParSeen.kept));
        done();
    }
    @IsTest
    static void jobFromTrigger() {
        Upper__c up = new Upper__c(Name = 'up', Key__c = 'k');
        Upper__c top = new Upper__c(Name = 'top', Key__c = 't');
        insert new List<Upper__c>{ up, top };
        Child__c x = new Child__c(Name = 'one', Up__c = up.Id, Master__c = top.Id, RecordTypeId = Child__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName().get('Kind').getRecordTypeId());
        ParSeen.active = true;
        ParSeen.act = 'job';
        try {
            Test.startTest();
            insert x;
            Test.stopTest();
        } catch (Exception e) {
            ParSeen.rows.add('thrown: ' + e.getTypeName() + ' ' + e.getMessage());
        }
        ParSeen.active = false;
        done();
    }
}
