trigger NprvUnrelatedTrigger on Contact (before insert) {
    for (Contact item : Trigger.new) {
        item.Description = NprvTriggerRoot.value();
    }
}
