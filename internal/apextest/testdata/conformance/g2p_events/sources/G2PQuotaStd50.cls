@IsTest private class G2PQuotaStd50 {

    private static List<SObject> makeRows(String kind, Integer count) {
        List<SObject> events = new List<SObject>();
        Schema.SObjectType objectType = Schema.getGlobalDescribe().get(kind);
        for (Integer i = 0; i < count; i++) events.add(objectType.newSObject());
        return events;
    }
    private static String summary(List<Database.SaveResult> results) {
        List<String> ranges = new List<String>();
        String previous = '';
        Integer count = 0;
        for (Database.SaveResult row : results) {
            List<String> codes = new List<String>();
            for (Database.Error problem : row.getErrors()) {
                codes.add(String.valueOf(problem.getStatusCode()));
            }
            String label = String.valueOf(row.isSuccess()) + '/' +
                String.valueOf(row.getId() == null) + '/' + String.join(codes, ',');
            if (count > 0 && previous != label) {
                ranges.add(count + '*' + previous);
                count = 0;
            }
            previous = label;
            count++;
        }
        if (count > 0) ranges.add(count + '*' + previous);
        return String.join(ranges, ';');
    }

    @IsTest static void probe() {
        Map<String,String> vals = new Map<String,String>();
        try {
            vals.put('standard498', summary(EventBus.publish(makeRows('BatchApexErrorEvent', 498))));
        } catch (Exception ex) {
            vals.put('standard498', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('standard4', summary(EventBus.publish(makeRows('BatchApexErrorEvent', 4))));
        } catch (Exception ex) {
            vals.put('standard4', ex.getTypeName() + '|' + ex.getMessage());
        }
        try {
            vals.put('custom504', summary(EventBus.publish(makeRows('G2PQuota__e', 504))));
        } catch (Exception ex) {
            vals.put('custom504', ex.getTypeName() + '|' + ex.getMessage());
        }

        System.assert(false, 'G2P|' + JSON.serialize(vals));
    }
}
