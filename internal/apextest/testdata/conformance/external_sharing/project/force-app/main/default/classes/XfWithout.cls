public without sharing class XfWithout {
    public static List<SObject> run(String soql, List<Id> ids) { return Database.query(soql); }
    public static Integer count(String soql, List<Id> ids) { return Database.countQuery(soql); }
    public static List<List<SObject>> find(String sosl) { return Search.query(sosl); }
    public static Database.SaveResult edit(SObject o) { return Database.update(o, false); }
    public static Database.SaveResult add(SObject o) { return Database.insert(o, false); }
    public static Database.DeleteResult remove(Id i) { return Database.delete(i, false); }
    public static Database.SaveResult editAsUser(SObject o) {
        Database.SaveResult r;
        r = Database.update(o, false, AccessLevel.USER_MODE); //UM
        return r;
    }
}
