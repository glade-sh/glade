trigger CheckMatch on Account (before update, before delete) {
    if (Trigger.isDelete) {
        for (Account a : Trigger.old) if (a.Site=='reject') a.addError('refused');
    } else {
        for (Account a : Trigger.new) if (a.Site=='reject') a.addError('refused');
    }
}
