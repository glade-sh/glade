// Dynamic put and get of WorkCapacityUsage.ServiceTerritoryId in anonymous Apex.
// HEAD prints 'OBS put=ok;get=null' at 55-58. Merge base prints 'OBS put=System.SObjectException;get=System.SObjectException'.
SObject row = Schema.getGlobalDescribe().get('workcapacityusage').newSObject();
String put;
String got;
try {
    row.put('ServiceTerritoryId', null);
    put = 'ok';
} catch (Exception e) {
    put = e.getTypeName();
}
try {
    got = String.valueOf(row.get('ServiceTerritoryId'));
} catch (Exception e) {
    got = e.getTypeName();
}
System.debug('OBS put=' + put + ';get=' + got);
