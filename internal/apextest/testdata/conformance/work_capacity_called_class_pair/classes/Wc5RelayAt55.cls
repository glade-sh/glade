public without sharing class Wc5RelayAt55 {
    public static String run() {
        Schema.SObjectType t = Schema.getGlobalDescribe().get('workcapacitylimit');
        if (t == null) return 'object=absent';
        SObject s = t.newSObject();
        String put;
        try { s.put('ServiceTerritoryId', null); put = 'ok ' + s.get('ServiceTerritoryId'); }
        catch (Exception e) { put = 'EXC ' + e.getTypeName(); }
        String q;
        try { q = String.valueOf(Database.query('SELECT Id FROM WorkCapacityLimit ORDER BY ServiceTerritoryId NULLS FIRST LIMIT 1').size()); }
        catch (Exception e) { q = 'EXC ' + e.getTypeName(); }
        return 'put=' + put + ';query=' + q;
    }
}
