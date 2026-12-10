trigger GwTrigger on Account (before insert) {
    for (Account record : Trigger.new) {
        if (record.Name == 'Gw trigger reject') {
            record.addError('  trigger  ');
        }
    }
}
