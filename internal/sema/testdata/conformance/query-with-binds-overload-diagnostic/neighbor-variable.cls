@IsTest private class QwbNeighbor {
 @IsTest static void probe() {
String value = 'A';
List<Account> rows = Database.queryWithBinds('SELECT Id FROM Account WHERE Name = :name', new Map<String,Object>{'name' => value});
 }
}
