trigger CountMatches on Account (before update, before delete) {
    for (Account a : Trigger.isDelete ? Trigger.old : Trigger.new) {
        ModeProbe.events += (Trigger.isDelete ? 'D' : 'U') + (a.Phone == null ? 'v' : 'h') +
            (a.Description == null ? '-' : '+');
        if (ModeProbe.reject) a.addError('Rejected');
    }
}
