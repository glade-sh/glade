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
try { observed=String.valueOf(Database.query(q,AccessLevel.SYSTEM_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('original-SYSTEM_MODE='+observed);
try { observed=String.valueOf(Database.query(q,AccessLevel.USER_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('original-USER_MODE='+observed);
try { observed=String.valueOf(Database.query('SELECT RecordId, MaxAccessLevel'+clause,AccessLevel.SYSTEM_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('level-SYSTEM_MODE='+observed);
try { observed=String.valueOf(Database.query('SELECT RecordId, MaxAccessLevel'+clause,AccessLevel.USER_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('level-USER_MODE='+observed);
try { observed=String.valueOf(Database.query('SELECT RecordId, HasTransferAccess'+clause,AccessLevel.SYSTEM_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('transfer-SYSTEM_MODE='+observed);
try { observed=String.valueOf(Database.query('SELECT RecordId, HasTransferAccess'+clause,AccessLevel.USER_MODE).size()); }
catch(Exception e) { observed=e.getTypeName()+' '+e.getMessage(); }
output.add('transfer-USER_MODE='+observed);
System.assert(false,'G2URA '+String.join(output,';'));
