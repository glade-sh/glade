trigger SnTrig on Contact (before update) {
    Object o;
    for (Schema.Contact c : Trigger.new) {
        o = c.Account?.Name;
        o = c.Account.get('Name');
    }
    o = Trigger.new[0].Account.Name;
    o = Trigger.newMap.get(null).Account.Name;
    o = Trigger.old[0].LastName;
}
