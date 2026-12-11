String prefix = WorkOrder.SObjectType.getDescribe().getKeyPrefix() + '00000000000A';
String full = String.valueOf(Id.valueOf(prefix));
WorkOrder first = new WorkOrder(Id=full, Subject='First');
WorkOrder second = new WorkOrder(Id=full.left(17) + 'A', Subject='Second');
Set<Id> keys = new Set<Id>{first.Id, second.Id};
r = 'samePrefix=' + String.valueOf(first.Id).left(15).equals(String.valueOf(second.Id).left(15))
    + '|equal=' + (first.Id == second.Id) + '|keys=' + keys.size();
