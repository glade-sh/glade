@IsTest private class T7UWinOppB { @IsTest static void run(){ String z='';
User u=new User(Alias='t7u',LastName='T7Upd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username='T7Upd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='T7Full'].Id);
 System.runAs(u){
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id LIMIT 1) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one ')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.def.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.USER.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.def='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.user='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ Account a=new Account(Name='a'); insert as system a; Account b=new Account(Name='b'); insert as system b; Opportunity c=new Opportunity(Name='c',AccountId=a.Id,StageName='Prospecting',CloseDate=Date.today()); insert as system c; Id one=a.Id;
   Opportunity got=(Opportunity)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Opportunities ORDER BY Id) FROM Account WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Opportunities')[0]; update as system new Opportunity(Id=c.Id,AccountId=b.Id); got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   Opportunity s=[SELECT Name,AccountId FROM Opportunity WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='opp.ORDER.update.SYST.system='+w+'/'+s.Name+'/'+(s.AccountId==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='opp.ORDER.update.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
 }
 System.assert(false,z); } }
