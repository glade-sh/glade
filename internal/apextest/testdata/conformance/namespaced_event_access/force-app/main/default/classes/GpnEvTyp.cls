@IsTest private class GpnEvTyp {
 static String err(Exception e){ return e.getTypeName()+' '+String.valueOf(e.getMessage()).replaceAll('(?<![A-Za-z0-9])(00|a0|001|003|005|00T|00U|002|0PS|00e)[A-Za-z0-9]{13,16}(?![A-Za-z0-9])','ID').left(300); }
 static User mk(String p){ User u=new User(Alias='gpev',Email='x@example.invalid',EmailEncodingKey='UTF-8',LastName='GpnEvCap',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gpnev-'+UserInfo.getOrganizationId()+'@gpnev.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(new User(Id=UserInfo.getUserId())){ insert u; } return u; }
 static User setup(String p, Boolean ps){ User u=mk(p); if(ps){ System.runAs(new User(Id=UserInfo.getUserId())){ List<PermissionSetAssignment> a=new List<PermissionSetAssignment>(); for(PermissionSet s:[SELECT Id FROM PermissionSet WHERE Name IN ('GpnEvSetPlain','GpnEvSetPref')]) a.add(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=s.Id)); insert a; } } return u; }
 static final List<String> EV=new List<String>{'GpnEvNone__e','GpnEvPsA__e','GpnEvPsB__e','GpnEvPrA__e','GpnEvPrB__e'};
 static String unused(){ String n=[SELECT NamespacePrefix FROM ApexClass WHERE Name='GpnEvTyp' LIMIT 1].NamespacePrefix; return n==null?'':n+'__'; }
 static void go(String p, Boolean ps){ User u=setup(p,ps);
  List<String> r=new List<String>();
  System.runAs(u){
   try{ GpnEvNone__e vNone=new GpnEvNone__e(Txt__c='x'); insert as user vNone; r.add('GpnEvNone__e\tinsertAsUserTyped\tok'); }catch(Exception z){ r.add('GpnEvNone__e\tinsertAsUserTyped\t'+err(z)); }
   try{ GpnEvPsA__e vPsA=new GpnEvPsA__e(Txt__c='x'); insert as user vPsA; r.add('GpnEvPsA__e\tinsertAsUserTyped\tok'); }catch(Exception z){ r.add('GpnEvPsA__e\tinsertAsUserTyped\t'+err(z)); }
   try{ GpnEvPsB__e vPsB=new GpnEvPsB__e(Txt__c='x'); insert as user vPsB; r.add('GpnEvPsB__e\tinsertAsUserTyped\tok'); }catch(Exception z){ r.add('GpnEvPsB__e\tinsertAsUserTyped\t'+err(z)); }
   try{ GpnEvPrA__e vPrA=new GpnEvPrA__e(Txt__c='x'); insert as user vPrA; r.add('GpnEvPrA__e\tinsertAsUserTyped\tok'); }catch(Exception z){ r.add('GpnEvPrA__e\tinsertAsUserTyped\t'+err(z)); }
   try{ GpnEvPrB__e vPrB=new GpnEvPrB__e(Txt__c='x'); insert as user vPrB; r.add('GpnEvPrB__e\tinsertAsUserTyped\tok'); }catch(Exception z){ r.add('GpnEvPrB__e\tinsertAsUserTyped\t'+err(z)); }
  }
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
