@IsTest private class NxEv {
 static User mk(String p){ User u=new User(Alias='nxe',Email='x@example.invalid',EmailEncodingKey='UTF-8',LastName='Cap',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='nxe-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(new User(Id=UserInfo.getUserId())){ insert u; } return u; }
 static String b(Boolean v){ return v?'1':'0'; }
 static String res(Database.SaveResult sr){ String m=''; for(Database.Error er:sr.getErrors()) m+=er.getStatusCode()+' '+er.getMessage(); return sr.isSuccess()+' '+m.left(200); }
 static void go(String p, String ps){ User u; try{ u=mk(p); }catch(Exception e){ System.assert(false,'NE|\nuser:'+e.getMessage()); }
  if(ps!=null){ System.runAs(new User(Id=UserInfo.getUserId())){ Id psid; if(ps=='MAD'||ps=='VAD'){ PermissionSet x=new PermissionSet(Name='Nx'+ps,Label='Nx'+ps,PermissionsViewAllData=true); if(ps=='MAD') x.PermissionsModifyAllData=true; insert x; psid=x.Id; } else psid=[SELECT Id FROM PermissionSet WHERE Name=:ps].Id; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=psid); } }
  List<String> r=new List<String>();
  System.runAs(u){ for(String o:new List<String>{'EvNone__e','EvPs__e'}){ Schema.SObjectType t=Schema.getGlobalDescribe().get(o); Schema.DescribeSObjectResult d=t.getDescribe();
    r.add(o+'.object:'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable()));
    SObject s=t.newSObject(); s.put('Txt__c','x'); try{ r.add(o+'.one:'+res(EventBus.publish(s))); }catch(Exception e){ r.add(o+'.one:'+e.getTypeName()+' '+e.getMessage()); }
    SObject s1=t.newSObject(); s1.put('Txt__c','x'); SObject s2=t.newSObject(); s2.put('Txt__c','y'); try{ List<String> l=new List<String>(); for(Database.SaveResult x:EventBus.publish(new List<SObject>{s1,s2})) l.add(res(x)); r.add(o+'.list:'+String.join(l,'; ')); }catch(Exception e){ r.add(o+'.list:'+e.getTypeName()+' '+e.getMessage()); }
  } }
  System.assert(false,'NE|\n'+String.join(r,'\n')); }

 @IsTest static void solution() { go('Solution Manager',null); }
 @IsTest static void plat() { go('GpePlat',null); }
 @IsTest static void cust_rd() { go('GpeCustom','GpeRd'); }
 @IsTest static void cm_rd() { go('Contract Manager','GpeRd'); }
 @IsTest static void mkt_rd() { go('Marketing User','GpeRd'); }
 @IsTest static void admin() { go('System Administrator',null); }
}
