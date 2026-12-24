public without sharing class XhWithout {
    public static Boolean add(SObject o) { return Database.insert(o, false).isSuccess(); }
}
