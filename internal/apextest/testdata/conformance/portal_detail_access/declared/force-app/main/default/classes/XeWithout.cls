public without sharing class XeWithout {
    public static List<SObject> run(String soql, List<Id> ids) { return Database.query(soql); }
    public static void save(SObject o) { insert o; }
}
