@IsTest private class ParentKeyAccess {
    @IsTest static void accessSingle() {
        Account p=new Account(Name='Parent');
        p.put('SingleKey__c','key');
        insert as system p;
        String answer='';
        for(String op:new List<String>{'insert','update','upsert'}){
            for(String mode:new List<String>{'default','system','user','dbSystem','dbUser'}){
                Contact c=new Contact(LastName=op+mode);
                if(op=='update') insert as system c;
                Account stub=new Account();
                stub.put('SingleKey__c','key');
                c.Account=stub;
                String result='OK';
                try {
                    if(op=='insert'){
                        if(mode=='default') insert c;
                        else if(mode=='system') insert as system c;
                        else if(mode=='user') insert as user c;
                        else {
                            Database.SaveResult r=Database.insert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='update'){
                        if(mode=='default') update c;
                        else if(mode=='system') update as system c;
                        else if(mode=='user') update as user c;
                        else {
                            Database.SaveResult r=Database.update(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='upsert'){
                        if(mode=='default') upsert c;
                        else if(mode=='system') upsert as system c;
                        else if(mode=='user') upsert as user c;
                        else {
                            Database.UpsertResult r=Database.upsert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                } catch(DmlException e) { result=String.valueOf(e.getDmlStatusCode(0)); }
                catch(Exception e) { result=e.getTypeName(); }
                List<Contact> found=[SELECT AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE];
                answer+=op+'/'+mode+'='+result+'/'+(found.isEmpty()?'absent':found[0].AccountId==p.Id?'linked':found[0].AccountId==null?'empty':'other')+'|';
            }
        }
        System.assert(false,answer);
    }
    @IsTest static void accessShared() {
        Account p=new Account(Name='Parent');
        p.put('SharedKey__c','key');
        insert as system p;
        String answer='';
        for(String op:new List<String>{'insert','update','upsert'}){
            for(String mode:new List<String>{'default','system','user','dbSystem','dbUser'}){
                Contact c=new Contact(LastName=op+mode);
                if(op=='update') insert as system c;
                Account stub=new Account();
                stub.put('SharedKey__c','key');
                c.Account=stub;
                String result='OK';
                try {
                    if(op=='insert'){
                        if(mode=='default') insert c;
                        else if(mode=='system') insert as system c;
                        else if(mode=='user') insert as user c;
                        else {
                            Database.SaveResult r=Database.insert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='update'){
                        if(mode=='default') update c;
                        else if(mode=='system') update as system c;
                        else if(mode=='user') update as user c;
                        else {
                            Database.SaveResult r=Database.update(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='upsert'){
                        if(mode=='default') upsert c;
                        else if(mode=='system') upsert as system c;
                        else if(mode=='user') upsert as user c;
                        else {
                            Database.UpsertResult r=Database.upsert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                } catch(DmlException e) { result=String.valueOf(e.getDmlStatusCode(0)); }
                catch(Exception e) { result=e.getTypeName(); }
                List<Contact> found=[SELECT AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE];
                answer+=op+'/'+mode+'='+result+'/'+(found.isEmpty()?'absent':found[0].AccountId==p.Id?'linked':found[0].AccountId==null?'empty':'other')+'|';
            }
        }
        System.assert(false,answer);
    }
    @IsTest static void accessEmail() {
        Contact p=new Contact(LastName='Parent');
        p.put('Email','parent@example.invalid');
        insert as system p;
        String answer='';
        for(String op:new List<String>{'insert','update','upsert'}){
            for(String mode:new List<String>{'default','system','user','dbSystem','dbUser'}){
                Contact c=new Contact(LastName=op+mode);
                if(op=='update') insert as system c;
                Contact stub=new Contact();
                stub.put('Email','parent@example.invalid');
                c.ReportsTo=stub;
                String result='OK';
                try {
                    if(op=='insert'){
                        if(mode=='default') insert c;
                        else if(mode=='system') insert as system c;
                        else if(mode=='user') insert as user c;
                        else {
                            Database.SaveResult r=Database.insert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='update'){
                        if(mode=='default') update c;
                        else if(mode=='system') update as system c;
                        else if(mode=='user') update as user c;
                        else {
                            Database.SaveResult r=Database.update(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                    else if(op=='upsert'){
                        if(mode=='default') upsert c;
                        else if(mode=='system') upsert as system c;
                        else if(mode=='user') upsert as user c;
                        else {
                            Database.UpsertResult r=Database.upsert(c,false,mode=='dbSystem'?AccessLevel.SYSTEM_MODE:AccessLevel.USER_MODE);
                            if(!r.isSuccess()) result=String.valueOf(r.getErrors()[0].getStatusCode());
                        }
                    }
                } catch(DmlException e) { result=String.valueOf(e.getDmlStatusCode(0)); }
                catch(Exception e) { result=e.getTypeName(); }
                List<Contact> found=[SELECT ReportsToId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE];
                answer+=op+'/'+mode+'='+result+'/'+(found.isEmpty()?'absent':found[0].ReportsToId==p.Id?'linked':found[0].ReportsToId==null?'empty':'other')+'|';
            }
        }
        System.assert(false,answer);
    }
    @IsTest static void pairDefault() {
        String answer='';
        for(String scenario:new List<String>{'first','last','bothValid','distinct'}){
            for(Boolean partial:new List<Boolean>{true,false}){
                String token=scenario+String.valueOf(partial);
                Contact a=new Contact(LastName='Left'+token);
                Contact b=new Contact(LastName='Right'+token);
                a.put('ChildKey__c',token);
                b.put('ChildKey__c',scenario=='distinct'?token+'B':token);
                Account stub=new Account();
                stub.put('SingleKey__c','missing');
                if(scenario=='first' || scenario=='distinct') a.Account=stub;
                if(scenario=='last') b.Account=stub;
                List<Contact> pair=new List<Contact>{a,b};
                answer+=token+'=';
                try {
                    if(partial){
                        for(Database.UpsertResult r:Database.upsert(pair,Schema.SObjectType.Contact.fields.getMap().get('ChildKey__c'),false)){
                            answer+=r.isSuccess()?'OK,':String.valueOf(r.getErrors()[0].getStatusCode())+',';
                        }
                    } else {
                        upsert pair ChildKey__c;
                        answer+='OK';
                    }
                } catch(DmlException e){
                    for(Integer i=0;i<e.getNumDml();i++) answer+=e.getDmlIndex(i)+'/'+e.getDmlStatusCode(i)+',';
                } catch(Exception e){ answer+=e.getTypeName(); }
                Set<String> names=new Set<String>{a.LastName,b.LastName};
                answer+='stored='+[SELECT count() FROM Contact WHERE LastName IN :names WITH SYSTEM_MODE]+'|';
            }
        }
        System.assert(false,answer);
    }
    @IsTest static void siblingDefault() {
        String answer='';
        for(String scenario:new List<String>{'two','one','changed','none'}){
            Account a=new Account(Name='A'+scenario);
            Account b=new Account(Name='B'+scenario);
            Account c=new Account(Name='C'+scenario);
            if(scenario=='two' || scenario=='one') a.put('SharedKey__c',scenario);
            if(scenario=='two' || scenario=='changed') b.put('SharedKey__c',scenario);
            insert as system new List<Account>{a,b,c};
            Account stub=new Account();
            stub.put('SharedKey__c',scenario);
            Account leftRow=new Account(Id=a.Id);
            leftRow.put('SharedKey__c',scenario);
            Account rightRow=new Account(Id=c.Id,Parent=stub);
            answer+=scenario+'=';
            try {
                update new List<Account>{leftRow,rightRow};
                answer+='OK';
            } catch(DmlException e){ answer+=e.getDmlIndex(0)+'/'+e.getDmlStatusCode(0); }
            catch(Exception e){ answer+=e.getTypeName(); }
            Account child=[SELECT ParentId FROM Account WHERE Id=:c.Id WITH SYSTEM_MODE];
            answer+='/'+(child.ParentId==null?'empty':child.ParentId==a.Id?'a':child.ParentId==b.Id?'b':'other')+'|';
        }
        System.assert(false,answer);
    }
    @IsTest static void pairSystem() {
        String answer='';
        for(String scenario:new List<String>{'first','last','bothValid','distinct'}){
            for(Boolean partial:new List<Boolean>{true,false}){
                String token=scenario+String.valueOf(partial);
                Contact a=new Contact(LastName='Left'+token);
                Contact b=new Contact(LastName='Right'+token);
                a.put('ChildKey__c',token);
                b.put('ChildKey__c',scenario=='distinct'?token+'B':token);
                Account stub=new Account();
                stub.put('SingleKey__c','missing');
                if(scenario=='first' || scenario=='distinct') a.Account=stub;
                if(scenario=='last') b.Account=stub;
                List<Contact> pair=new List<Contact>{a,b};
                answer+=token+'=';
                try {
                    if(partial){
                        for(Database.UpsertResult r:Database.upsert(pair,Schema.SObjectType.Contact.fields.getMap().get('ChildKey__c'),false,AccessLevel.SYSTEM_MODE)){
                            answer+=r.isSuccess()?'OK,':String.valueOf(r.getErrors()[0].getStatusCode())+',';
                        }
                    } else {
                        upsert as system pair ChildKey__c;
                        answer+='OK';
                    }
                } catch(DmlException e){
                    for(Integer i=0;i<e.getNumDml();i++) answer+=e.getDmlIndex(i)+'/'+e.getDmlStatusCode(i)+',';
                } catch(Exception e){ answer+=e.getTypeName(); }
                Set<String> names=new Set<String>{a.LastName,b.LastName};
                answer+='stored='+[SELECT count() FROM Contact WHERE LastName IN :names WITH SYSTEM_MODE]+'|';
            }
        }
        System.assert(false,answer);
    }
    @IsTest static void siblingSystem() {
        String answer='';
        for(String scenario:new List<String>{'two','one','changed','none'}){
            Account a=new Account(Name='A'+scenario);
            Account b=new Account(Name='B'+scenario);
            Account c=new Account(Name='C'+scenario);
            if(scenario=='two' || scenario=='one') a.put('SharedKey__c',scenario);
            if(scenario=='two' || scenario=='changed') b.put('SharedKey__c',scenario);
            insert as system new List<Account>{a,b,c};
            Account stub=new Account();
            stub.put('SharedKey__c',scenario);
            Account leftRow=new Account(Id=a.Id);
            leftRow.put('SharedKey__c',scenario);
            Account rightRow=new Account(Id=c.Id,Parent=stub);
            answer+=scenario+'=';
            try {
                update as system new List<Account>{leftRow,rightRow};
                answer+='OK';
            } catch(DmlException e){ answer+=e.getDmlIndex(0)+'/'+e.getDmlStatusCode(0); }
            catch(Exception e){ answer+=e.getTypeName(); }
            Account child=[SELECT ParentId FROM Account WHERE Id=:c.Id WITH SYSTEM_MODE];
            answer+='/'+(child.ParentId==null?'empty':child.ParentId==a.Id?'a':child.ParentId==b.Id?'b':'other')+'|';
        }
        System.assert(false,answer);
    }
    @IsTest static void control() {
        Account a=new Account(Name='Control');
        insert as system a;
        Contact c=new Contact(LastName='Control',AccountId=a.Id);
        insert as system c;
        System.assertEquals(a.Id,[SELECT AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE].AccountId);
        System.assert(false,'linked');
    }
}
