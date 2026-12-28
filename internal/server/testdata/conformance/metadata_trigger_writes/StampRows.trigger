trigger StampRows on Account (before insert, before update) {
    for (Account a : Trigger.new) {
        if (a.Name == 'Blocked') a.addError('Blocked by trigger');
        a.Description = Trigger.isInsert ? 'created' : 'changed';
    }
}
