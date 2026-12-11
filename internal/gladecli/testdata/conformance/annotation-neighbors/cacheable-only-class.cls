public class Probe { @AuraEnabled(cacheable=true) public static String probe() { return 'ok'; } }
