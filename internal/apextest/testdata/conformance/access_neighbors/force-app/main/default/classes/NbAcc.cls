@IsTest private class NbAcc {
 static String b(Boolean v){ return v?'1':'0'; }
 static String f(Schema.DescribeFieldResult d){ return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable()); }
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(110); }
 static User actor(String p,Boolean granted){ User me=new User(Id=UserInfo.getUserId()); User u=new User(Alias='nba',Email='nb@example.invalid',EmailEncodingKey='UTF-8',LastName='Nb',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='nba-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(me){ insert u; if(granted) insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='NbSet'].Id); } return u; }
 static void go(String p,Boolean granted){ User u=actor(p,granted); List<String> r=new List<String>(); System.runAs(u){ for(String o:new List<String>{'User','Contract','Asset','Pricebook2'}){ String l=o.toLowerCase();
   r.add(l+'.field:'+f(Schema.getGlobalDescribe().get(o).getDescribe().fields.getMap().get('NbTxt__c').getDescribe()));
   try{ r.add(l+'.query:'+(Database.query('SELECT NbTxt__c FROM '+o+' LIMIT 1').size()>=0)); }catch(Exception e){ r.add(l+'.query:'+err(e)); }
   try{ r.add(l+'.userMode:'+(Database.query('SELECT NbTxt__c FROM '+o+' WITH USER_MODE LIMIT 1').size()>=0)); }catch(Exception e){ r.add(l+'.userMode:'+err(e)); } } }
  System.assert(false,'NB|'+p+(granted?' +set':'')+'\n'+String.join(r,'\n')); }
 static void std(String p){ User u=actor(p,false); List<String> r=new List<String>(); System.runAs(u){ for(String o:new List<String>{'Account','Opportunity','Contact','Lead','Case','Campaign','Contract','Asset','Product2','Pricebook2','User','Task','Event'}){ Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(o).getDescribe(); Map<String,Schema.SObjectField> m=d.fields.getMap(); Integer open=0; for(Schema.SObjectField x:m.values()) if(x.getDescribe().isAccessible()) open++;
   r.add(o.toLowerCase()+':'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())+' id='+f(m.get('id').getDescribe())+' created='+f(m.get('createddate').getDescribe())+' any='+b(open>0)); } }
  System.assert(false,'ST|'+p+'\n'+String.join(r,'\n')); }
 static String own(String l){ return l+'.user:'+f(User.NbTxt__c.getDescribe())+'\n'+l+'.contract:'+f(Contract.NbTxt__c.getDescribe())+'\n'+l+'.asset:'+f(Asset.NbTxt__c.getDescribe())+'\n'+l+'.pricebook2:'+f(Schema.getGlobalDescribe().get('Pricebook2').getDescribe().fields.getMap().get('NbTxt__c').getDescribe()); }
 @IsTest static void n0() { go('NbBare',false); }
 @IsTest static void n1() { go('NbObj',false); }
 @IsTest static void n2() { go('NbObj',true); }
 @IsTest static void n3() { go('Standard User',false); }
 @IsTest static void n4() { go('Marketing User',false); }
 @IsTest static void n5() { go('Standard Platform User',false); }
 @IsTest static void s0() { std('NbBare'); }
 @IsTest static void s1() { std('NbObj'); }
 @IsTest static void s2() { std('Standard User'); }
 @IsTest static void s3() { std('Standard Platform User'); }
 @IsTest static void s4() { std('Minimum Access - Salesforce'); }
 @IsTest static void a0() { User me=[SELECT Id FROM User WHERE Id=:UserInfo.getUserId()]; List<String> r=new List<String>{own('before')}; System.runAs(me){ r.add(own('inside')); } r.add(own('after')); System.assert(false,'AD|admin\n'+String.join(r,'\n')); }
}
