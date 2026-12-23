public without sharing class OtvWithoutSharingReader {
    public static List<SObject> read(String soql) { return Database.query(soql); }
}
