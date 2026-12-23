@IsTest private class T7UCaseStd { @IsTest static void run(){ String z='';
User u=new User(Alias='t7u',LastName='T7Upd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username='T7Upd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u;
 System.runAs(u){
  z+='flags='+Case.AccountId.getDescribe().isAccessible()+Case.AccountId.getDescribe().isUpdateable()+' | ';
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.def.def='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.def.def=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as user got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.def.user='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.def.user=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as system got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.def.system='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.def.system=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.USER.def='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.USER.def=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as user got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.USER.user='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.USER.user=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as system got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.USER.system='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.USER.system=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.SYST.def='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.SYST.def=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as user got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.SYST.user='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.SYST.user=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Case c=new Case(Subject='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   SObject got=((SObject)Database.query('SELECT Id,(SELECT Id,Description FROM Cases) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Cases')[0]; update as system new Case(Id=c.Id,AccountId=b.Id); got.put('Description','q'); String w;
   try{ update as system got; w='ok'; }catch(Exception e2){ w=e2.getTypeName()+':'+e2.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Case s=[SELECT Description,AccountId FROM Case WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='case.SYST.system='+w+'/'+s.Description+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e2){ z+='case.SYST.system=SETUP '+e2.getTypeName()+':'+e2.getMessage().left(60)+' | '; }
 }
 System.assert(false,z); } }
