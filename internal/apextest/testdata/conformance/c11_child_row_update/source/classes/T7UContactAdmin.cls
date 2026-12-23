@IsTest private class T7UContactAdmin { @IsTest static void run(){ String z='';
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.def.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.def.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.def.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.USER.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.USER.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.USER.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.SYST.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.SYST.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.dyn.SYST.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.dyn.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.def.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.def.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one ][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.def.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.USER.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.USER.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH USER_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.USER.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.SYST.def='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.SYST.user='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Contact c=new Contact(LastName='c',AccountId=a.Id); insert as system c; Id one=a.Id;
   Contact got=(Contact)((SObject)[SELECT Id,(SELECT Id,LastName FROM Contacts) FROM Account WHERE Id=:one WITH SYSTEM_MODE][0]).getSObjects('Contacts')[0]; update as system new Contact(Id=c.Id,AccountId=b.Id); got.LastName='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Contact s=[SELECT LastName,AccountId FROM Contact WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='contact.inl.SYST.system='+w+'/'+s.LastName+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='contact.inl.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
 System.assert(false,z); } }
