public class TvLoop {
    public static Integer loopBind(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n++; }
        return n;
    }
    public static Integer loopNoBind() {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c]) { n++; }
        return n;
    }
    public static Integer loopTwoBinds(String p, String q) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p AND Name != :q]) { n++; }
        return n;
    }
    public static Integer loopList(String p) {
        Integer n = 0;
        for (List<TvLog__c> chunk : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n += chunk.size(); }
        return n;
    }
    public static Integer loopSecond(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name FROM TvLog__c WHERE Name LIKE :p]) { n++; }
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n++; }
        return n;
    }
    public static Integer assignBind(String p) {
        List<TvLog__c> rows = [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p];
        return rows.size();
    }
    public static Integer loopDynamic(String p) {
        Integer n = 0;
        for (TvLog__c r : Database.query('SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p')) { n++; }
        return n;
    }
    public static Integer loopWhereOnly(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name FROM TvLog__c WHERE Phase__c = :p]) { n++; }
        return n;
    }
    public static Integer loopSystemMode(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p WITH SYSTEM_MODE]) { n++; }
        return n;
    }
    public static Integer loopUserMode(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p WITH USER_MODE]) { n++; }
        return n;
    }
}
