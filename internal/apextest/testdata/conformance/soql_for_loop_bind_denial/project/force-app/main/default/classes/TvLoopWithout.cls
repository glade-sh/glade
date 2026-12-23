public without sharing class TvLoopWithout {
    public static Integer loopBind(String p) {
        Integer n = 0;
        for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n++; }
        return n;
    }
}
