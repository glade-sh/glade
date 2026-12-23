// Dynamic SOQL naming WorkCapacityUsage.ServiceTerritoryId in anonymous Apex.
// HEAD prints 'OBS ok|ok' at 55-58. Merge base prints 'OBS System.QueryException|System.QueryException'.
String got = '';
for (String soql : new List<String>{
        'SELECT Id, ServiceTerritoryId FROM WorkCapacityUsage',
        'SELECT Id FROM WorkCapacityUsage WHERE ServiceTerritoryId = null'}) {
    String one;
    try {
        Database.query(soql);
        one = 'ok';
    } catch (Exception e) {
        one = e.getTypeName();
    }
    got += (got == '' ? '' : '|') + one;
}
System.debug('OBS ' + got);
