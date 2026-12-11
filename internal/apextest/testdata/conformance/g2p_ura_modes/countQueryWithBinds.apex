Id actor=UserInfo.getUserId();
Account owned=new Account(Name='G2Ura account');
insert owned;
Id target=owned.Id;
String clause=' FROM UserRecordAccess WHERE UserId=:actor AND RecordId=:target';
String fields='SELECT RecordId, HasReadAccess, HasEditAccess';
String q=fields+clause;
Map<String,Object> m=new Map<String,Object>{'actor'=>actor,'target'=>target};
String observed;
List<String> output=new List<String>();
try { observed=String.valueOf(Database.countQueryWithBinds('SELECT COUNT()'+clause,m,AccessLevel.SYSTEM_MODE)); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('SYSTEM_MODE='+observed);
try { observed=String.valueOf(Database.countQueryWithBinds('SELECT COUNT()'+clause,m,AccessLevel.USER_MODE)); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('USER_MODE='+observed);
try { observed=String.valueOf(Database.countQueryWithBinds('SELECT COUNT() FROM Account WHERE Id=:target',m,AccessLevel.USER_MODE)); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('account-control='+observed);
System.assert(false,'G2URA '+String.join(output,';'));
