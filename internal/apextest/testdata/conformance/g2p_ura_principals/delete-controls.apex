User subject = [SELECT Id FROM User WHERE LastName='G2Ura Principal' AND IsActive=false LIMIT 1];
SObject target = subject;
List<SObject> targets = new List<SObject>{target};
List<String> parts = new List<String>();
try {Database.DeleteResult[] r=Database.delete(targets,false); parts.add(r[0].isSuccess()?'ok':r[0].getErrors()[0].getStatusCode()+' '+r[0].getErrors()[0].getMessage());} catch(Exception e){parts.add(e.getTypeName()+' '+e.getMessage());}
try {Database.DeleteResult r=Database.delete(target,true); parts.add(r.isSuccess()?'ok':'failed');} catch(Exception e){parts.add(e.getTypeName()+' '+e.getMessage());}
try {Database.DeleteResult r=Database.delete(subject.Id,false); parts.add(r.isSuccess()?'ok':r.getErrors()[0].getStatusCode()+' '+r.getErrors()[0].getMessage());} catch(Exception e){parts.add(e.getTypeName()+' '+e.getMessage());}
try {List<Id> ids = new List<Id>{subject.Id}; Database.DeleteResult[] r=Database.delete(ids,false); parts.add(r[0].isSuccess()?'ok':r[0].getErrors()[0].getStatusCode()+' '+r[0].getErrors()[0].getMessage());} catch(Exception e){parts.add(e.getTypeName()+' '+e.getMessage());}
Account control=new Account(Name='G2Ura delete control'); insert control;
try {List<SObject> mixed=new List<SObject>{control,target}; Database.DeleteResult[] r=Database.delete(mixed,false); parts.add('mixed='+r[0].isSuccess()+','+r[1].isSuccess());} catch(Exception e){parts.add(e.getTypeName()+' '+e.getMessage());}
System.assert(false,'G2URA '+String.join(parts,'|'));
