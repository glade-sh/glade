String countResult;
try {
    Integer rows = [SELECT COUNT() FROM SiteDetail];
    countResult = String.valueOf(rows);
} catch (QueryException e) {
    countResult = e.getMessage();
}
String listResult;
try {
    List<SiteDetail> rows = [SELECT DurableId FROM SiteDetail LIMIT 1];
    listResult = String.valueOf(rows.size());
} catch (QueryException e) {
    listResult = e.getMessage();
}
String otherFieldResult;
try {
    Integer rows = [SELECT COUNT() FROM SiteDetail WHERE SecureUrl != null];
    otherFieldResult = String.valueOf(rows);
} catch (QueryException e) {
    otherFieldResult = e.getMessage();
}
Site root = [SELECT Id FROM Site WHERE Name = 'SyntheticRoot'];
String fullKey = String.valueOf(root.Id);
String shortKey = fullKey.substring(0, 15);
List<String> keys = new List<String>{fullKey};
String notEqualResult;
try {
    Integer rows = [SELECT COUNT() FROM SiteDetail WHERE DurableId != :fullKey];
    notEqualResult = String.valueOf(rows);
} catch (QueryException e) {
    notEqualResult = e.getMessage();
}
String notInResult;
try {
    Integer rows = [SELECT COUNT() FROM SiteDetail WHERE DurableId NOT IN :keys];
    notInResult = String.valueOf(rows);
} catch (QueryException e) {
    notInResult = e.getMessage();
}
Integer inRows = [SELECT COUNT() FROM SiteDetail WHERE DurableId IN :keys];
Integer andRows = [SELECT COUNT() FROM SiteDetail WHERE DurableId = :fullKey AND IsRegistrationEnabled = false];
Integer orRows = [SELECT COUNT() FROM SiteDetail WHERE DurableId = :fullKey OR DurableId = :shortKey];
System.debug('GLADEFILTER|' + countResult + '|' + listResult + '|' + otherFieldResult
    + '|' + notEqualResult + '|' + notInResult + '|' + inRows + '|' + andRows + '|' + orRows);
