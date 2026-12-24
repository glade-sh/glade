public with sharing class XhWith {
    public static Integer count(String soql, List<Id> ids) { return Database.countQuery(soql); }
}
