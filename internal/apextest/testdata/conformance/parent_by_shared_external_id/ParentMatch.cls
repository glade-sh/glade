@IsTest private class ParentMatch {
    private static String identity(Id value,Id expected){
        if(value==null) return 'null';
        return value==expected ? 'existing' : 'assigned';
    }
    private static String detail(Database.Error e){
        return '|status='+e.getStatusCode()+'|message='+e.getMessage()+'|fields='+JSON.serialize(e.getFields());
    }
    private static String run(Boolean custom,String op,Boolean partial,String matches){
        Account p=new Account(Name='Alpha',ProbeKey__c='shared');
        Account q=new Account(Name='Beta',ProbeKey__c='shared');
        if(matches!='zero') insert as system p;
        if(matches=='two' || matches=='oneDeleted') insert as system q;
        if(matches=='deleted' || matches=='oneDeleted') delete as system p;
        Contact c=new Contact(LastName='probe');
        if(op=='update' || op=='upsertKnown') insert as system c;
        Id oldId=c.Id;
        if(custom) c.Alternate__r=new Account(ProbeKey__c='shared');
        else c.Account=new Account(ProbeKey__c='shared');
        String s=''; Id returned;
        try {
            if(!partial){
                if(op=='insert') insert c;
                else if(op=='update') update c;
                else upsert c;
                returned=c.Id;
                s='saved';
            } else if(op=='insert' || op=='update'){
                Database.SaveResult result;
                if(op=='insert') result=Database.insert(c,false);
                else result=Database.update(c,false);
                returned=result.getId();
                s='success='+result.isSuccess();
                for(Database.Error e:result.getErrors()) s+=detail(e);
            } else {
                Database.UpsertResult result=Database.upsert(c,false);
                returned=result.getId();
                s='success='+result.isSuccess()+'|created='+result.isCreated();
                for(Database.Error e:result.getErrors()) s+=detail(e);
            }
        } catch(DmlException e){
            s=e.getTypeName()+'|exception='+e.getMessage()+'|status='+e.getDmlStatusCode(0)+'|message='+e.getDmlMessage(0)+'|fields='+JSON.serialize(e.getDmlFieldNames(0))+'|exceptionId='+identity(e.getDmlId(0),oldId);
        } catch(Exception e){ s=e.getTypeName()+'|exception='+e.getMessage(); }
        List<Contact> found=[SELECT Id,AccountId,Alternate__c FROM Contact WHERE LastName='probe' WITH SYSTEM_MODE];
        s+='|returned='+identity(returned,oldId)+'|input='+identity(c.Id,oldId)+'|stored='+found.size();
        for(Contact stored:found){
            Id key=custom ? stored.Alternate__c : stored.AccountId;
            s+='|link='+(key==null?'null':key==p.Id?'first':key==q.Id?'second':'other')+'|returnedStored='+(returned==stored.Id);
        }
        return s;
    }
    @IsTest static void accountinsertStatementtwo() {
        System.assert(false,run(false,'insert',false,'two'));
    }
    @IsTest static void accountinsertStatementzero() {
        System.assert(false,run(false,'insert',false,'zero'));
    }
    @IsTest static void accountinsertStatementone() {
        System.assert(false,run(false,'insert',false,'one'));
    }
    @IsTest static void controlaccountinsertStatement() {
        String s=run(false,'insert',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountinsertStatementdeleted() {
        System.assert(false,run(false,'insert',false,'deleted'));
    }
    @IsTest static void accountinsertStatementoneDeleted() {
        System.assert(false,run(false,'insert',false,'oneDeleted'));
    }
    @IsTest static void accountinsertPartialtwo() {
        System.assert(false,run(false,'insert',true,'two'));
    }
    @IsTest static void accountinsertPartialzero() {
        System.assert(false,run(false,'insert',true,'zero'));
    }
    @IsTest static void accountinsertPartialone() {
        System.assert(false,run(false,'insert',true,'one'));
    }
    @IsTest static void controlaccountinsertPartial() {
        String s=run(false,'insert',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountinsertPartialdeleted() {
        System.assert(false,run(false,'insert',true,'deleted'));
    }
    @IsTest static void accountinsertPartialoneDeleted() {
        System.assert(false,run(false,'insert',true,'oneDeleted'));
    }
    @IsTest static void accountupdateStatementtwo() {
        System.assert(false,run(false,'update',false,'two'));
    }
    @IsTest static void accountupdateStatementzero() {
        System.assert(false,run(false,'update',false,'zero'));
    }
    @IsTest static void accountupdateStatementone() {
        System.assert(false,run(false,'update',false,'one'));
    }
    @IsTest static void controlaccountupdateStatement() {
        String s=run(false,'update',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupdateStatementdeleted() {
        System.assert(false,run(false,'update',false,'deleted'));
    }
    @IsTest static void accountupdateStatementoneDeleted() {
        System.assert(false,run(false,'update',false,'oneDeleted'));
    }
    @IsTest static void accountupdatePartialtwo() {
        System.assert(false,run(false,'update',true,'two'));
    }
    @IsTest static void accountupdatePartialzero() {
        System.assert(false,run(false,'update',true,'zero'));
    }
    @IsTest static void accountupdatePartialone() {
        System.assert(false,run(false,'update',true,'one'));
    }
    @IsTest static void controlaccountupdatePartial() {
        String s=run(false,'update',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupdatePartialdeleted() {
        System.assert(false,run(false,'update',true,'deleted'));
    }
    @IsTest static void accountupdatePartialoneDeleted() {
        System.assert(false,run(false,'update',true,'oneDeleted'));
    }
    @IsTest static void accountupsertNewStatementtwo() {
        System.assert(false,run(false,'upsertNew',false,'two'));
    }
    @IsTest static void accountupsertNewStatementzero() {
        System.assert(false,run(false,'upsertNew',false,'zero'));
    }
    @IsTest static void accountupsertNewStatementone() {
        System.assert(false,run(false,'upsertNew',false,'one'));
    }
    @IsTest static void controlaccountupsertNewStatement() {
        String s=run(false,'upsertNew',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupsertNewStatementdeleted() {
        System.assert(false,run(false,'upsertNew',false,'deleted'));
    }
    @IsTest static void accountupsertNewStatementoneDeleted() {
        System.assert(false,run(false,'upsertNew',false,'oneDeleted'));
    }
    @IsTest static void accountupsertNewPartialtwo() {
        System.assert(false,run(false,'upsertNew',true,'two'));
    }
    @IsTest static void accountupsertNewPartialzero() {
        System.assert(false,run(false,'upsertNew',true,'zero'));
    }
    @IsTest static void accountupsertNewPartialone() {
        System.assert(false,run(false,'upsertNew',true,'one'));
    }
    @IsTest static void controlaccountupsertNewPartial() {
        String s=run(false,'upsertNew',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupsertNewPartialdeleted() {
        System.assert(false,run(false,'upsertNew',true,'deleted'));
    }
    @IsTest static void accountupsertNewPartialoneDeleted() {
        System.assert(false,run(false,'upsertNew',true,'oneDeleted'));
    }
    @IsTest static void accountupsertKnownStatementtwo() {
        System.assert(false,run(false,'upsertKnown',false,'two'));
    }
    @IsTest static void accountupsertKnownStatementzero() {
        System.assert(false,run(false,'upsertKnown',false,'zero'));
    }
    @IsTest static void accountupsertKnownStatementone() {
        System.assert(false,run(false,'upsertKnown',false,'one'));
    }
    @IsTest static void controlaccountupsertKnownStatement() {
        String s=run(false,'upsertKnown',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupsertKnownStatementdeleted() {
        System.assert(false,run(false,'upsertKnown',false,'deleted'));
    }
    @IsTest static void accountupsertKnownStatementoneDeleted() {
        System.assert(false,run(false,'upsertKnown',false,'oneDeleted'));
    }
    @IsTest static void accountupsertKnownPartialtwo() {
        System.assert(false,run(false,'upsertKnown',true,'two'));
    }
    @IsTest static void accountupsertKnownPartialzero() {
        System.assert(false,run(false,'upsertKnown',true,'zero'));
    }
    @IsTest static void accountupsertKnownPartialone() {
        System.assert(false,run(false,'upsertKnown',true,'one'));
    }
    @IsTest static void controlaccountupsertKnownPartial() {
        String s=run(false,'upsertKnown',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void accountupsertKnownPartialdeleted() {
        System.assert(false,run(false,'upsertKnown',true,'deleted'));
    }
    @IsTest static void accountupsertKnownPartialoneDeleted() {
        System.assert(false,run(false,'upsertKnown',true,'oneDeleted'));
    }
    @IsTest static void custominsertStatementtwo() {
        System.assert(false,run(true,'insert',false,'two'));
    }
    @IsTest static void custominsertStatementzero() {
        System.assert(false,run(true,'insert',false,'zero'));
    }
    @IsTest static void custominsertStatementone() {
        System.assert(false,run(true,'insert',false,'one'));
    }
    @IsTest static void controlcustominsertStatement() {
        String s=run(true,'insert',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void custominsertStatementdeleted() {
        System.assert(false,run(true,'insert',false,'deleted'));
    }
    @IsTest static void custominsertStatementoneDeleted() {
        System.assert(false,run(true,'insert',false,'oneDeleted'));
    }
    @IsTest static void custominsertPartialtwo() {
        System.assert(false,run(true,'insert',true,'two'));
    }
    @IsTest static void custominsertPartialzero() {
        System.assert(false,run(true,'insert',true,'zero'));
    }
    @IsTest static void custominsertPartialone() {
        System.assert(false,run(true,'insert',true,'one'));
    }
    @IsTest static void controlcustominsertPartial() {
        String s=run(true,'insert',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void custominsertPartialdeleted() {
        System.assert(false,run(true,'insert',true,'deleted'));
    }
    @IsTest static void custominsertPartialoneDeleted() {
        System.assert(false,run(true,'insert',true,'oneDeleted'));
    }
    @IsTest static void customupdateStatementtwo() {
        System.assert(false,run(true,'update',false,'two'));
    }
    @IsTest static void customupdateStatementzero() {
        System.assert(false,run(true,'update',false,'zero'));
    }
    @IsTest static void customupdateStatementone() {
        System.assert(false,run(true,'update',false,'one'));
    }
    @IsTest static void controlcustomupdateStatement() {
        String s=run(true,'update',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupdateStatementdeleted() {
        System.assert(false,run(true,'update',false,'deleted'));
    }
    @IsTest static void customupdateStatementoneDeleted() {
        System.assert(false,run(true,'update',false,'oneDeleted'));
    }
    @IsTest static void customupdatePartialtwo() {
        System.assert(false,run(true,'update',true,'two'));
    }
    @IsTest static void customupdatePartialzero() {
        System.assert(false,run(true,'update',true,'zero'));
    }
    @IsTest static void customupdatePartialone() {
        System.assert(false,run(true,'update',true,'one'));
    }
    @IsTest static void controlcustomupdatePartial() {
        String s=run(true,'update',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupdatePartialdeleted() {
        System.assert(false,run(true,'update',true,'deleted'));
    }
    @IsTest static void customupdatePartialoneDeleted() {
        System.assert(false,run(true,'update',true,'oneDeleted'));
    }
    @IsTest static void customupsertNewStatementtwo() {
        System.assert(false,run(true,'upsertNew',false,'two'));
    }
    @IsTest static void customupsertNewStatementzero() {
        System.assert(false,run(true,'upsertNew',false,'zero'));
    }
    @IsTest static void customupsertNewStatementone() {
        System.assert(false,run(true,'upsertNew',false,'one'));
    }
    @IsTest static void controlcustomupsertNewStatement() {
        String s=run(true,'upsertNew',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupsertNewStatementdeleted() {
        System.assert(false,run(true,'upsertNew',false,'deleted'));
    }
    @IsTest static void customupsertNewStatementoneDeleted() {
        System.assert(false,run(true,'upsertNew',false,'oneDeleted'));
    }
    @IsTest static void customupsertNewPartialtwo() {
        System.assert(false,run(true,'upsertNew',true,'two'));
    }
    @IsTest static void customupsertNewPartialzero() {
        System.assert(false,run(true,'upsertNew',true,'zero'));
    }
    @IsTest static void customupsertNewPartialone() {
        System.assert(false,run(true,'upsertNew',true,'one'));
    }
    @IsTest static void controlcustomupsertNewPartial() {
        String s=run(true,'upsertNew',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupsertNewPartialdeleted() {
        System.assert(false,run(true,'upsertNew',true,'deleted'));
    }
    @IsTest static void customupsertNewPartialoneDeleted() {
        System.assert(false,run(true,'upsertNew',true,'oneDeleted'));
    }
    @IsTest static void customupsertKnownStatementtwo() {
        System.assert(false,run(true,'upsertKnown',false,'two'));
    }
    @IsTest static void customupsertKnownStatementzero() {
        System.assert(false,run(true,'upsertKnown',false,'zero'));
    }
    @IsTest static void customupsertKnownStatementone() {
        System.assert(false,run(true,'upsertKnown',false,'one'));
    }
    @IsTest static void controlcustomupsertKnownStatement() {
        String s=run(true,'upsertKnown',false,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupsertKnownStatementdeleted() {
        System.assert(false,run(true,'upsertKnown',false,'deleted'));
    }
    @IsTest static void customupsertKnownStatementoneDeleted() {
        System.assert(false,run(true,'upsertKnown',false,'oneDeleted'));
    }
    @IsTest static void customupsertKnownPartialtwo() {
        System.assert(false,run(true,'upsertKnown',true,'two'));
    }
    @IsTest static void customupsertKnownPartialzero() {
        System.assert(false,run(true,'upsertKnown',true,'zero'));
    }
    @IsTest static void customupsertKnownPartialone() {
        System.assert(false,run(true,'upsertKnown',true,'one'));
    }
    @IsTest static void controlcustomupsertKnownPartial() {
        String s=run(true,'upsertKnown',true,'one'); System.assert(s.contains('|link=first|returnedStored=true'),s);
    }
    @IsTest static void customupsertKnownPartialdeleted() {
        System.assert(false,run(true,'upsertKnown',true,'deleted'));
    }
    @IsTest static void customupsertKnownPartialoneDeleted() {
        System.assert(false,run(true,'upsertKnown',true,'oneDeleted'));
    }
}
