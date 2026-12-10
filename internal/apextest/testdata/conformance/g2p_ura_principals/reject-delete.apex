User subject=[SELECT Id FROM User WHERE LastName='G2Ura Principal' AND IsActive=false LIMIT 1];
SObject target=subject;
String outcome;
try { Database.DeleteResult r=Database.delete(target,false); outcome=r.isSuccess()?'deleted':String.valueOf(r.getErrors()[0].getStatusCode())+' '+r.getErrors()[0].getMessage(); }
catch(Exception e){ outcome=e.getTypeName()+' '+e.getMessage(); }
System.assert(false,'G2URA '+outcome);
