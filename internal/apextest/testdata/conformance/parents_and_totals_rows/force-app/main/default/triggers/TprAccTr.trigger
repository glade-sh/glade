trigger TprAccTr on Account (before insert, after insert) {
    if (TprLog.live) {
        List<String> n = new List<String>(); for (Account a : Trigger.new) n.add(a.Name + '/' + a.TprExt__c);
        TprLog.add('account ' + (Trigger.isBefore ? 'before' : 'after') + ' x' + Trigger.size + ' ' + n);
        if (Trigger.isBefore) for (Account a : Trigger.new) if (a.Name == 'bad') a.addError('refused');
    }
}