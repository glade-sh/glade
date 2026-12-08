trigger GladeOrderCodeProbe on Order (before insert, after insert, before update, after update) {
    for (Order row : Trigger.new) {
        GladeStatusCodeProbe.events.add('Order/' + Trigger.operationType + '/' + row.Status + '/' + row.StatusCode);
    }
}
