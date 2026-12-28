@IsTest
private class ParentKeyMore {
    @IsTest static void managerLogin() {
        User p = [SELECT Id, Username, Email FROM User WHERE Id=:UserInfo.getUserId()];
        String answer = '';
        for (Boolean hit : new List<Boolean>{true,false}) {
            for (String op : new List<String>{'insert','update'}) {
                for (String mode : new List<String>{'default','user','system'}) {
                    User c = ParentSeed.child();
                    String result = 'OK';
                    try {
                        if (op=='update') ParentSeed.save(c);
                        c.Manager = new User(Username=hit ? p.Username : 'missing@example.invalid');
                        if (op=='insert') {
                            if (mode=='default') insert c;
                            else if (mode=='user') insert as user c;
                            else insert as system c;
                        } else {
                            if (mode=='default') update c;
                            else if (mode=='user') update as user c;
                            else update as system c;
                        }
                    } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
                    catch (Exception e) { result = e.getTypeName(); }
                    List<User> found = [SELECT ManagerId FROM User WHERE Id=:c.Id];
                    answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                        found[0].ManagerId==p.Id ? 'linked' : found[0].ManagerId==null ? 'empty' : 'other')+'|';
                }
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void managerEmail() {
        User p = [SELECT Id, Username, Email FROM User WHERE Id=:UserInfo.getUserId()];
        String answer = '';
        for (Boolean hit : new List<Boolean>{true,false}) {
            for (String op : new List<String>{'insert','update'}) {
                for (String mode : new List<String>{'default','user','system'}) {
                    User c = ParentSeed.child();
                    String result = 'OK';
                    try {
                        if (op=='update') ParentSeed.save(c);
                        c.Manager = new User(Email=hit ? p.Email : 'missing@example.invalid');
                        if (op=='insert') {
                            if (mode=='default') insert c;
                            else if (mode=='user') insert as user c;
                            else insert as system c;
                        } else {
                            if (mode=='default') update c;
                            else if (mode=='user') update as user c;
                            else update as system c;
                        }
                    } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
                    catch (Exception e) { result = e.getTypeName(); }
                    List<User> found = [SELECT ManagerId FROM User WHERE Id=:c.Id];
                    answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                        found[0].ManagerId==p.Id ? 'linked' : found[0].ManagerId==null ? 'empty' : 'other')+'|';
                }
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void supervisor() {
        Contact p = new Contact(LastName='Parent', Email='parent@example.invalid');
        ParentSeed.save(p);
        String answer = '';
        for (Boolean hit : new List<Boolean>{true,false}) {
            for (String op : new List<String>{'insert','update'}) {
                for (String mode : new List<String>{'default','user','system'}) {
                    Contact c = new Contact(LastName='Child');
                    String result = 'OK';
                    try {
                        if (op=='update') ParentSeed.save(c);
                        c.ReportsTo = new Contact(Email=hit ? p.Email : 'missing@example.invalid');
                        if (op=='insert') {
                            if (mode=='default') insert c;
                            else if (mode=='user') insert as user c;
                            else insert as system c;
                        } else {
                            if (mode=='default') update c;
                            else if (mode=='user') update as user c;
                            else update as system c;
                        }
                    } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
                    catch (Exception e) { result = e.getTypeName(); }
                    List<Contact> found = [SELECT ReportsToId FROM Contact WHERE Id=:c.Id];
                    answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                        found[0].ReportsToId==p.Id ? 'linked' : found[0].ReportsToId==null ? 'empty' : 'other')+'|';
                }
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void caseContact() {
        Contact p = new Contact(LastName='Parent', Email='parent@example.invalid');
        ParentSeed.save(p);
        String answer = '';
        for (Boolean hit : new List<Boolean>{true,false}) {
            for (String op : new List<String>{'insert','update'}) {
                for (String mode : new List<String>{'default','user','system'}) {
                    Case c = new Case(Subject='Child', Origin='Phone', Status='New');
                    String result = 'OK';
                    try {
                        if (op=='update') ParentSeed.save(c);
                        c.Contact = new Contact(Email=hit ? p.Email : 'missing@example.invalid');
                        if (op=='insert') {
                            if (mode=='default') insert c;
                            else if (mode=='user') insert as user c;
                            else insert as system c;
                        } else {
                            if (mode=='default') update c;
                            else if (mode=='user') update as user c;
                            else update as system c;
                        }
                    } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
                    catch (Exception e) { result = e.getTypeName(); }
                    List<Case> found = [SELECT ContactId FROM Case WHERE Id=:c.Id];
                    answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                        found[0].ContactId==p.Id ? 'linked' : found[0].ContactId==null ? 'empty' : 'other')+'|';
                }
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void staffLogin() {
        User p = [SELECT Id, Username, Email FROM User WHERE Id=:UserInfo.getUserId()];
        String answer = '';
        for (Boolean hit : new List<Boolean>{true,false}) {
            for (String op : new List<String>{'insert','update'}) {
                for (String mode : new List<String>{'default','user','system'}) {
                    Contact c = new Contact(LastName='Child');
                    String result = 'OK';
                    try {
                        if (op=='update') ParentSeed.save(c);
                        c.Staff__r = new User(Username=hit ? p.Username : 'missing@example.invalid');
                        if (op=='insert') {
                            if (mode=='default') insert c;
                            else if (mode=='user') insert as user c;
                            else insert as system c;
                        } else {
                            if (mode=='default') update c;
                            else if (mode=='user') update as user c;
                            else update as system c;
                        }
                    } catch (DmlException e) { result = String.valueOf(e.getDmlStatusCode(0)); }
                    catch (Exception e) { result = e.getTypeName(); }
                    List<Contact> found = [SELECT Staff__c FROM Contact WHERE Id=:c.Id];
                    answer += hit+'/'+op+'/'+mode+'='+result+'/'+(found.isEmpty() ? 'absent' :
                        found[0].Staff__c==p.Id ? 'linked' : found[0].Staff__c==null ? 'empty' : 'other')+'|';
                }
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void mixedAccount() {
        String answer = '';
        for (Boolean first : new List<Boolean>{true,false}) {
            for (Boolean valid : new List<Boolean>{true,false}) {
                String k = 'key'+first+valid;
                Account c = new Account(Name='Child');
                ParentSeed.save(c);
                Account p = new Account(Name=valid ? 'Parent' : null, LinkKey__c=k);
                Account u = new Account(Id=c.Id, Parent=new Account(LinkKey__c=k));
                List<Account> rows = first ? new List<Account>{p,u} : new List<Account>{u,p};
                answer += first+'/'+valid+'=';
                for (Database.UpsertResult res : Database.upsert(rows,Account.LinkKey__c,false)) {
                    answer += (res.isSuccess() ? 'OK' : String.valueOf(res.getErrors()[0].getStatusCode()))+',';
                }
                Account stored = [SELECT ParentId FROM Account WHERE Id=:c.Id];
                answer += (stored.ParentId==null ? 'empty' : stored.ParentId==p.Id ? 'linked' : 'other')+'|';
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void mixedContact() {
        String answer = '';
        for (Boolean first : new List<Boolean>{true,false}) {
            for (Boolean valid : new List<Boolean>{true,false}) {
                String k = 'key'+first+valid;
                Contact c = new Contact(LastName='Child');
                ParentSeed.save(c);
                Contact p = new Contact(LastName=valid ? 'Parent' : null, LinkKey__c=k);
                Contact u = new Contact(Id=c.Id, ReportsTo=new Contact(LinkKey__c=k));
                List<Contact> rows = first ? new List<Contact>{p,u} : new List<Contact>{u,p};
                answer += first+'/'+valid+'=';
                for (Database.UpsertResult res : Database.upsert(rows,Contact.LinkKey__c,false)) {
                    answer += (res.isSuccess() ? 'OK' : String.valueOf(res.getErrors()[0].getStatusCode()))+',';
                }
                Contact stored = [SELECT ReportsToId FROM Contact WHERE Id=:c.Id];
                answer += (stored.ReportsToId==null ? 'empty' : stored.ReportsToId==p.Id ? 'linked' : 'other')+'|';
            }
        }
        System.assert(false,answer);
    }

    @IsTest static void assignLeadKey() {
        Lead row = new Lead();
        row.Key__c = 'x';
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void constructLeadKey() {
        Lead row = new Lead(Key__c='x');
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void assignLeadPlain() {
        Lead row = new Lead();
        row.Plain__c = 'x';
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void constructLeadPlain() {
        Lead row = new Lead(Plain__c='x');
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void dynamicLead() {
        String answer = '';
        for (String name : new List<String>{'Key__c','Plain__c'}) {
            Lead row = new Lead();
            answer += name+'=';
            try { row.put(name,'x'); answer += 'OK'; }
            catch (Exception e) { answer += e.getTypeName()+'/'+e.getMessage(); }
            try { answer += '/read='+String.valueOf(row.get(name)); }
            catch (Exception e) { answer += '/'+e.getTypeName()+'/'+e.getMessage(); }
            answer += '|';
        }
        System.assert(false,answer);
    }

    @IsTest static void assignCaseKey() {
        Case row = new Case();
        row.Key__c = 'x';
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void constructCaseKey() {
        Case row = new Case(Key__c='x');
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void assignCasePlain() {
        Case row = new Case();
        row.Plain__c = 'x';
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void constructCasePlain() {
        Case row = new Case(Plain__c='x');
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void dynamicCase() {
        String answer = '';
        for (String name : new List<String>{'Key__c','Plain__c'}) {
            Case row = new Case();
            answer += name+'=';
            try { row.put(name,'x'); answer += 'OK'; }
            catch (Exception e) { answer += e.getTypeName()+'/'+e.getMessage(); }
            try { answer += '/read='+String.valueOf(row.get(name)); }
            catch (Exception e) { answer += '/'+e.getTypeName()+'/'+e.getMessage(); }
            answer += '|';
        }
        System.assert(false,answer);
    }

    @IsTest static void assignOpportunityKey() {
        Opportunity row = new Opportunity();
        row.Key__c = 'x';
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void constructOpportunityKey() {
        Opportunity row = new Opportunity(Key__c='x');
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void assignOpportunityPlain() {
        Opportunity row = new Opportunity();
        row.Plain__c = 'x';
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void constructOpportunityPlain() {
        Opportunity row = new Opportunity(Plain__c='x');
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void dynamicOpportunity() {
        String answer = '';
        for (String name : new List<String>{'Key__c','Plain__c'}) {
            Opportunity row = new Opportunity();
            answer += name+'=';
            try { row.put(name,'x'); answer += 'OK'; }
            catch (Exception e) { answer += e.getTypeName()+'/'+e.getMessage(); }
            try { answer += '/read='+String.valueOf(row.get(name)); }
            catch (Exception e) { answer += '/'+e.getTypeName()+'/'+e.getMessage(); }
            answer += '|';
        }
        System.assert(false,answer);
    }

    @IsTest static void assignParcelKey() {
        Parcel__c row = new Parcel__c();
        row.Key__c = 'x';
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void constructParcelKey() {
        Parcel__c row = new Parcel__c(Key__c='x');
        System.assert(false,'value='+row.Key__c);
    }

    @IsTest static void assignParcelPlain() {
        Parcel__c row = new Parcel__c();
        row.Plain__c = 'x';
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void constructParcelPlain() {
        Parcel__c row = new Parcel__c(Plain__c='x');
        System.assert(false,'value='+row.Plain__c);
    }

    @IsTest static void dynamicParcel() {
        String answer = '';
        for (String name : new List<String>{'Key__c','Plain__c'}) {
            Parcel__c row = new Parcel__c();
            answer += name+'=';
            try { row.put(name,'x'); answer += 'OK'; }
            catch (Exception e) { answer += e.getTypeName()+'/'+e.getMessage(); }
            try { answer += '/read='+String.valueOf(row.get(name)); }
            catch (Exception e) { answer += '/'+e.getTypeName()+'/'+e.getMessage(); }
            answer += '|';
        }
        System.assert(false,answer);
    }
}
