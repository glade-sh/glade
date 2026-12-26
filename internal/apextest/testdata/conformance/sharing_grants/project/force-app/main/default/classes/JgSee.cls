public with sharing class JgSee {
    public static Set<Id> hits(String t, List<Id> ids) { return new Map<Id, SObject>(Database.query('SELECT Id FROM ' + t + ' WHERE Id IN :ids WITH SYSTEM_MODE')).keySet(); }
}
