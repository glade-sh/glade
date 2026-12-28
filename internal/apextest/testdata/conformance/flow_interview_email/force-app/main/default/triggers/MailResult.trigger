trigger MailResult on EmailMessage (before insert, after insert) {
    MailEvents.log += Trigger.isBefore ? ' before' : ' after';
    for (EmailMessage m : Trigger.new) {
        if (m.Subject == 'bad' && Trigger.isBefore) m.addError('refused');
        if (m.Subject == 'before' && Trigger.isBefore || m.Subject == 'after' && Trigger.isAfter) throw new MailEvents.StopException('declined');
    }
}
