User picked = [SELECT Id FROM User WHERE LastName = 'FirOracleStandard' LIMIT 1];
Case sample = new Case(Subject='Fir oracle parcel');
insert sample;
Id subjectId = picked.Id;
Id recordId = sample.Id;
String q = 'SELECT RecordId, HasReadAccess, HasEditAccess FROM UserRecordAccess WHERE UserId = :subjectId AND RecordId = :recordId';
Map<String,Object> binds = new Map<String,Object>{'subjectId'=>subjectId,'recordId'=>recordId};
String outcome;
try { outcome = 'result=' + String.valueOf(Database.getQueryLocatorWithBinds(q, binds, AccessLevel.SYSTEM_MODE) != null); }
catch (Exception e) { outcome = e.getTypeName() + ' ' + e.getMessage(); }
System.assert(false, 'ORACLE ' + outcome);
