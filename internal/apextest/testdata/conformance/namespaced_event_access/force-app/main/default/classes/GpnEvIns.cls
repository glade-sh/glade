@IsTest private class GpnEvIns {
 static String err(Exception e){ return e.getTypeName()+' '+String.valueOf(e.getMessage()).replaceAll('(?<![A-Za-z0-9])(00|a0|001|003|005|00T|00U|002|0PS|00e)[A-Za-z0-9]{13,16}(?![A-Za-z0-9])','ID').left(300); }
 static User mk(String p){ User u=new User(Alias='gpev',Email='x@example.invalid',EmailEncodingKey='UTF-8',LastName='GpnEvCap',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gpnev-'+UserInfo.getOrganizationId()+'@gpnev.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(new User(Id=UserInfo.getUserId())){ insert u; } return u; }
 static User setup(String p, Boolean ps){ User u=mk(p); if(ps){ System.runAs(new User(Id=UserInfo.getUserId())){ List<PermissionSetAssignment> a=new List<PermissionSetAssignment>(); for(PermissionSet s:[SELECT Id FROM PermissionSet WHERE Name IN ('GpnEvSetPlain','GpnEvSetPref')]) a.add(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=s.Id)); insert a; } } return u; }
 static final List<String> EV=new List<String>{'GpnEvNone__e','GpnEvPsA__e','GpnEvPsB__e','GpnEvPrA__e','GpnEvPrB__e'};
 static String pre(){ String n=[SELECT NamespacePrefix FROM ApexClass WHERE Name='GpnEvIns' LIMIT 1].NamespacePrefix; return n==null?'':n+'__'; }
 static void go(String p, Boolean ps){ String x=pre(); User u=setup(p,ps);
  List<String> r=new List<String>();
  System.runAs(u){ for(String o:EV){
    Schema.SObjectType t=(Schema.getGlobalDescribe().containsKey(x+o)?Schema.getGlobalDescribe().get(x+o):Schema.getGlobalDescribe().get(o));
    String fn=t.getDescribe().fields.getMap().containsKey(x+'Txt__c')?x+'Txt__c':'Txt__c'; SObject s=t.newSObject(); s.put(fn,'x');
    try{ insert as user s; r.add(o+'\tinsertAsUser\tok'); }catch(Exception e){ r.add(o+'\tinsertAsUser\t'+err(e)); }
  } }
  System.assert(false,'GPNEV\n'+String.join(r,'\n')+'\nEND'); }
 @IsTest static void cust() { go('GpnEvProfPlain',false); }
 @IsTest static void cust_ps() { go('GpnEvProfPlain',true); }
 @IsTest static void custb() { go('GpnEvProfPref',false); }
 @IsTest static void custb_ps() { go('GpnEvProfPref',true); }
 @IsTest static void cm() { go('Contract Manager',false); }
 @IsTest static void cm_ps() { go('Contract Manager',true); }
 @IsTest static void mkt() { go('Marketing User',false); }
 @IsTest static void mkt_ps() { go('Marketing User',true); }
 @IsTest static void std() { go('Standard User',false); }
 @IsTest static void std_ps() { go('Standard User',true); }
 @IsTest static void adm() { go('System Administrator',false); }
 @IsTest static void adm_ps() { go('System Administrator',true); }
}
