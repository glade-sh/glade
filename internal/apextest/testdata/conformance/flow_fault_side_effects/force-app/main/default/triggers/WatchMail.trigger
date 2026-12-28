trigger WatchMail on EmailMessage (before insert) {
    SideLog.events += ' M' + Trigger.size;
    for (EmailMessage row : Trigger.new) {
        if (row.Subject.contains('bad')) row.addError('refused mail');
        if (row.Subject.contains('boom')) throw new SideLog.BoomException('thrown mail');
    }
}
