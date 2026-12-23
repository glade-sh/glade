@IsTest private class T7UAcctFull { @IsTest static void run(){ String z='';
User u=new User(Alias='t7u',LastName='T7Upd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username='T7Upd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='T7Full'].Id);
 System.runAs(u){
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.def.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.def.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.def.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.USER.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.USER.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.USER.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.SYST.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.SYST.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.dyn.SYST.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.dyn.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.def.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.def.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one ][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.def.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.USER.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.USER.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.USER.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.SYST.def='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.SYST.user='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; T7Alpha__c c=new T7Alpha__c(Name='c',Acct__c=a.Id); insert as system c; Id one=a.Id;
   T7Alpha__c got=(T7Alpha__c)((SObject)[SELECT Id,(SELECT Id,Name FROM T7Alphas__r) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('T7Alphas__r')[0]; update as system new T7Alpha__c(Id=c.Id,Acct__c=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Alpha__c s=[SELECT Name,Acct__c FROM T7Alpha__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='acct.inl.SYST.system='+w+'/'+s.Name+'/'+(s.Acct__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='acct.inl.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
 }
 System.assert(false,z); } }
