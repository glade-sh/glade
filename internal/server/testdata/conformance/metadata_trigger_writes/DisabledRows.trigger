trigger DisabledRows on Account (before insert, before update) {
    for (Account a : Trigger.new) a.AccountNumber = 'disabled';
}
