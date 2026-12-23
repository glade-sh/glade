String p = 'k%';
String s;
try {
    Integer n = 0;
    for (TvLog__c r : [SELECT Name, Phase__c FROM TvLog__c WHERE Name LIKE :p]) { n++; }
    s = 'OK|' + n;
} catch (Exception e) { s = e.getTypeName() + '|' + e.getMessage(); }
System.debug('OBS ' + s);
