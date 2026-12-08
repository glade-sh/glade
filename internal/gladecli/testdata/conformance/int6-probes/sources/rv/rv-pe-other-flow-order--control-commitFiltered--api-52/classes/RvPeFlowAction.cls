public class RvPeFlowAction {
    @InvocableMethod(label='Write Flow observation')
    public static void recordPhase(List<String> route) {
        for (String value : route) {
            if (value == 'observe') {
                insert new RvPeLog__c(Name='aftercommit-flow');
            }
        }
    }
}
