public __SHARING__ sharing class __CLASS__ {
    public static Integer countRows(String obj, List<Id> ids) {
        return Database.query('SELECT Id FROM ' + obj + ' WHERE Id IN :ids WITH SYSTEM_MODE').size();
    }
    public static String checkRows(String obj, List<Id> ids, AccessLevel mode) {
        String read = '', written = '';
        try {
            Set<Id> hits = new Map<Id, SObject>(Database.query('SELECT Id FROM ' + obj + ' WHERE Id IN :ids', mode)).keySet();
            for (Id i : ids) read += hits.contains(i) ? '1' : '0';
        } catch (Exception e) { read = '!' + e.getTypeName(); }
        List<SObject> changes = new List<SObject>();
        for (Id i : ids) {
            SObject row = i.getSObjectType().newSObject();
            row.put('Id', i);
            row.put('Description', 'edited');
            changes.add(row);
        }
        try {
            for (Database.SaveResult r : Database.update(changes, false, mode)) written += r.isSuccess() ? '1' : '0';
        } catch (Exception e) { written = '!' + e.getTypeName(); }
        return read + '/' + written;
    }
}
