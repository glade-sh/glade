public with sharing class FlowOffsetAction {
    public class OffsetRequest {
        @InvocableVariable(required=false)
        public Integer offset;
    }
    @InvocableMethod(label='Flow Offset Action')
    public static List<Integer> run(List<OffsetRequest> requests) {
        List<Integer> results = new List<Integer>();
        for (OffsetRequest r : requests) {
            results.add(r.offset == null ? 0 : r.offset);
        }
        return results;
    }
}
