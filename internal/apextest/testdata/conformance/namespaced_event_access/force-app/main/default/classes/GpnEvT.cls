@IsTest private class GpnEvT {
 static String b(Boolean v){ return v?'1':'0'; }
 static String sr(Database.SaveResult x){ String m=''; for(Database.Error er:x.getErrors()) m+=er.getStatusCode()+' '+er.getMessage(); return String.valueOf(x.isSuccess())+' '+m.left(200); }
 static String err(Exception e){ return e.getTypeName()+' '+String.valueOf(e.getMessage()).replaceAll('(?<![A-Za-z0-9])(00|a0|001|003|005|00T|00U|002|0PS|00e)[A-Za-z0-9]{13,16}(?![A-Za-z0-9])','ID').left(300); }
 static User mk(String p){ User u=new User(Alias='gpev',Email='x@example.invalid',EmailEncodingKey='UTF-8',LastName='GpnEvCap',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gpnev-'+UserInfo.getOrganizationId()+'@gpnev.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(new User(Id=UserInfo.getUserId())){ insert u; } return u; }
 static User setup(String p, Boolean ps){ User u=mk(p); if(ps){ System.runAs(new User(Id=UserInfo.getUserId())){ List<PermissionSetAssignment> a=new List<PermissionSetAssignment>(); for(PermissionSet s:[SELECT Id FROM PermissionSet WHERE Name IN ('GpnEvSetPlain','GpnEvSetPref')]) a.add(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=s.Id)); insert a; } } return u; }
 static final List<String> EV=new List<String>{'GpnEvNone__e','GpnEvPsA__e','GpnEvPsB__e','GpnEvPrA__e','GpnEvPrB__e'};
 static String pre(){ String n=[SELECT NamespacePrefix FROM ApexClass WHERE Name='GpnEvT' LIMIT 1].NamespacePrefix; return n==null?'':n+'__'; }
 static void go(String p, Boolean ps){ String x=pre(); User u=setup(p,ps);
  List<String> r=new List<String>();
  List<String> rows=new List<String>(); for(ObjectPermissions o:[SELECT SobjectType,PermissionsRead,PermissionsCreate FROM ObjectPermissions WHERE Parent.Profile.Name=:p]) if(o.SobjectType.containsIgnoreCase('GpnEv')) rows.add(o.SobjectType+':'+b(o.PermissionsRead)+b(o.PermissionsCreate)); rows.sort(); r.add('-\tprofileRows\t'+String.join(rows,','));
  System.runAs(u){ for(String o:EV){
    Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe(); r.add(o+'\tglobalMap\tplain='+b(g.containsKey(o))+' prefixed='+b(g.containsKey(x+o)));
    Schema.SObjectType t=g.get(x+o); if(t==null){ t=g.get(o); } Schema.DescribeSObjectResult d=t.getDescribe(); Map<String,Schema.SObjectField> fm=d.fields.getMap();
    r.add(o+'\tfieldMap\tplain='+b(fm.containsKey('Txt__c'))+' prefixed='+b(fm.containsKey(x+'Txt__c')));
    String fn=fm.containsKey(x+'Txt__c')?x+'Txt__c':'Txt__c'; Schema.DescribeFieldResult f=fm.get(fn).getDescribe();
    r.add(o+'\tobject\t'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable()));
    r.add(o+'\tfield\t'+b(f.isAccessible())+b(f.isCreateable())+b(f.isUpdateable()));
    for(AccessType a:new List<AccessType>{AccessType.CREATABLE,AccessType.READABLE}){ SObject s=t.newSObject(); s.put(fn,'x');
      try{ SObjectAccessDecision z=Security.stripInaccessible(a,new List<SObject>{s}); r.add(o+'\tstrip.'+a.name()+'\tok kept='+b(z.getRecords()[0].isSet(fn))+' removed='+z.getRemovedFields().size()); }catch(Exception e){ r.add(o+'\tstrip.'+a.name()+'\t'+err(e)); } }
    SObject s=t.newSObject(); s.put(fn,'x');
    try{ r.add(o+'\tpublish\t'+sr(EventBus.publish(s))); }catch(Exception e){ r.add(o+'\tpublish\t'+err(e)); }
    SObject s1=t.newSObject(); s1.put(fn,'y'); SObject s2=t.newSObject(); s2.put(fn,'z'); List<SObject> l=new List<SObject>{s1,s2};
    try{ List<String> m=new List<String>(); for(Database.SaveResult q:EventBus.publish(l)) m.add(sr(q)); r.add(o+'\tpublishList\t'+String.join(m,' | ')); }catch(Exception e){ r.add(o+'\tpublishList\t'+err(e)); }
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
