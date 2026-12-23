@IsTest private class GpnOvAcc {
 static String b(Boolean v){ return v?'1':'0'; }
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(110); }
 static void go(String p){ User me=new User(Id=UserInfo.getUserId()); User u=new User(Alias='ova',Email='ov@example.invalid',EmailEncodingKey='UTF-8',LastName='Ov',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='ova-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(me){ insert u; }
  List<String> r=new List<String>(); for(ObjectPermissions x:[SELECT SobjectType,PermissionsRead,PermissionsCreate,PermissionsEdit,PermissionsDelete FROM ObjectPermissions WHERE Parent.Profile.Name=:p AND SobjectType IN ('Product2','Pricebook2','Lead','Campaign','Contact','Account') ORDER BY SobjectType]) r.add('row.'+x.SobjectType.toLowerCase()+':'+b(x.PermissionsRead)+b(x.PermissionsCreate)+b(x.PermissionsEdit)+b(x.PermissionsDelete));
  Product2 s=new Product2(Name='s'); insert s;
  System.runAs(u){ for(String o:new List<String>{'Product2','Pricebook2','Lead','Campaign','Contact','Account'}){ Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(o).getDescribe(); r.add('object.'+o.toLowerCase()+':'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())); }
   try{ s.Name='t'; Database.update(s,AccessLevel.USER_MODE); r.add('product2.updateUser:ok'); }catch(Exception e){ r.add('product2.updateUser:'+err(e)); }
   try{ r.add('product2.userMode:'+(Database.query('SELECT Id FROM Product2 WITH USER_MODE LIMIT 1').size()>=0)); }catch(Exception e){ r.add('product2.userMode:'+err(e)); } }
  System.runAs(u){ try{ r.add('account.userMode:'+(Database.query('SELECT Id FROM Account WITH USER_MODE LIMIT 1').size()>=0)); }catch(Exception e){ r.add('account.userMode:'+err(e)); } try{ Database.insert(new Account(Name='a'),AccessLevel.USER_MODE); r.add('account.insertUser:ok'); }catch(Exception e){ r.add('account.insertUser:'+err(e)); } try{ insert new Account(Name='a'); r.add('account.insert:ok'); }catch(Exception e){ r.add('account.insert:'+err(e)); } }
  System.assert(false,'OV|'+p+'\n'+String.join(r,'\n')); }
 @IsTest static void c0() { go('GpnProdEdit'); }
 @IsTest static void c1() { go('GpnAccNo'); }
 @IsTest static void c2() { go('GpnSeBare'); }
 @IsTest static void o0() { go('Marketing User'); }
 @IsTest static void o1() { go('Contract Manager'); }
 @IsTest static void o2() { go('Solution Manager'); }
 @IsTest static void o3() { go('Standard User'); }
}
