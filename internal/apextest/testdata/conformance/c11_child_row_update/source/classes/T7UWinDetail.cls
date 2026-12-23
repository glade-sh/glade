@IsTest private class T7UWinDetail { @IsTest static void run(){ String z='';
User u=new User(Alias='t7u',LastName='T7Upd',Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username='T7Upd.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='T7Full'].Id);
 System.runAs(u){
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.def.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.def.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.def.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.USER.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.USER.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.USER.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.SYST.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.SYST.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r LIMIT 5) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ update as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.LIMIT.update.SYST.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.LIMIT.update.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.def.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.def.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.def.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.def.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one ')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.def.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.def.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.USER.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.USER.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.USER.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.USER.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH USER_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.USER.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.USER.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.SYST.def='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.SYST.def=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as user got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.SYST.user='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.SYST.user=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
  try{ T7Parent__c a=new T7Parent__c(Name='a'); insert as system a; T7Parent__c b=new T7Parent__c(Name='b'); insert as system b; T7Detail__c c=new T7Detail__c(Name='c',Master__c=a.Id); insert as system c; Id one=a.Id;
   T7Detail__c got=(T7Detail__c)((SObject)Database.query('SELECT Id,(SELECT Id,Name FROM Details__r) FROM T7Parent__c WHERE Id=:one WITH SYSTEM_MODE')[0]).getSObjects('Details__r')[0];  got.Name='q'; String w;
   try{ upsert as system got; w='ok'; }catch(Exception e){ w=e.getTypeName()+':'+e.getMessage().left(110).replaceAll('[a-zA-Z0-9]{18}','ID'); }
   T7Detail__c s=[SELECT Name,Master__c FROM T7Detail__c WHERE Id=:c.Id WITH SYSTEM_MODE]; z+='detail.plain.upsert.SYST.system='+w+'/'+s.Name+'/'+(s.Master__c==a.Id?'old':'new')+' | ';
  }catch(Exception e){ z+='detail.plain.upsert.SYST.system=SETUP '+e.getTypeName()+':'+e.getMessage().left(60)+' | '; }
 }
 System.assert(false,z); } }
