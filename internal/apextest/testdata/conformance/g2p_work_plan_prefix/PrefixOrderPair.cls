public class PrefixOrderPair {
    // Both attempted primary keys share a stem. Neither suffix encodes its case.
    public static String stem() {
        return WorkOrder.SObjectType.getDescribe().getKeyPrefix() + '00000000A0bZ';
    }

    public static String status(Database.SaveResult result) {
        return result.isSuccess() ? 'saved' : String.valueOf(result.getErrors()[0].getStatusCode());
    }

    public static String seed() {
        String shortKey = stem();
        List<WorkOrder> orders = new List<WorkOrder>{
            new WorkOrder(Id=shortKey + 'AAA', Subject='Prefix pair east'),
            new WorkOrder(Id=shortKey + 'BBB', Subject='Prefix pair west')
        };
        String east = String.valueOf(orders[0].Id);
        String west = String.valueOf(orders[1].Id);
        Boolean sharedStem = east.left(15).equals(west.left(15));
        Boolean sameId = orders[0].Id == orders[1].Id;
        List<Database.SaveResult> results = Database.insert(orders, false);
        Integer matches = 0;
        for (WorkOrder row : [SELECT Id FROM WorkOrder WHERE Subject IN ('Prefix pair east', 'Prefix pair west')]) {
            if (String.valueOf(row.Id).left(15).equals(shortKey)) {
                matches++;
            }
        }
        return 'sharedStem=' + sharedStem + '|sameId=' + sameId + '|' + status(results[0]) + '|' + status(results[1]) + '|storedWithPrefix=' + matches;
    }
}
