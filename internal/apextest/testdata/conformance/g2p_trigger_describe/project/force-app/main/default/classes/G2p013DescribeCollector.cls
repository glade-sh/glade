public class G2p013DescribeCollector {
    public static Map<String,String> collect() {
        List<G2p013Describe__c> recs = new List<G2p013Describe__c>();
        for (Integer n = 50; n <= 68; n++) {
            recs.add(new G2p013Describe__c(Name = String.valueOf(n)));
        }
        insert recs;
        Map<String,String> result = new Map<String,String>();
        for (G2p013Describe__c r : [SELECT Name, Answer__c FROM G2p013Describe__c WHERE Id IN :recs]) {
            result.put(r.Name, r.Answer__c);
        }
        return result;
    }
}
