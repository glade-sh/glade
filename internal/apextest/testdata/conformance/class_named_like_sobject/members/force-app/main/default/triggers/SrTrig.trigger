trigger SrTrig on Contact (before update) {
    Object o = Trigger.new[0].Account.Owner.Name;
    o = Trigger.new[0].Account?.Owner?.Name;
    Trigger.new[0].Account.Name = 'x';
    o = Trigger.new[0].Account.Contacts[0].LastName;
}
