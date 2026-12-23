trigger L2BundleAct on ApptBundlePolicy (before insert, before update, after insert, after update, after undelete) {
    if (!L2BundleLog.off) L2BundleLog.events.add((Trigger.isBefore ? 'B' : 'A') + (Trigger.isInsert ? 'I' : Trigger.isUpdate ? 'U' : 'R') + Trigger.new.size());
    for (ApptBundlePolicy p : Trigger.new) {
        if (Trigger.isBefore && p.Name.startsWith('set')) p.Priority = 7;
        if (Trigger.isBefore && p.Name.startsWith('nob')) p.addError('refused before');
        if (Trigger.isAfter && !Trigger.isUndelete && p.Name.startsWith('noa')) p.addError('refused after');
        if (Trigger.isUndelete && p.Name.startsWith('nou')) p.addError('refused restore');
    }
}
