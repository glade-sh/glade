trigger IdsTrigger on Account (before insert, after insert, before update, after update) {
    if (IdsRun.rows != null) {
        IdsRun.see((Trigger.isBefore ? 'before ' : 'after ') + (Trigger.isInsert ? 'insert' : 'update'), Trigger.new);
        for (Account a : Trigger.new) {
            if (IdsRun.how == 'refuse 0' && a.Name == 'row 0' && Trigger.isBefore) {
                a.addError('refused');
            }
            if (IdsRun.how == 'refuse 400' && a.Name == 'row 400' && Trigger.isBefore) {
                a.addError('refused');
            }
            if (IdsRun.how == 'refuse 400 after' && a.Name == 'row 400' && Trigger.isAfter) {
                a.addError('refused');
            }
            if (IdsRun.how == 'refuse 0 after' && a.Name == 'row 0' && Trigger.isAfter) {
                a.addError('refused');
            }
            if (IdsRun.how == 'throw 400' && a.Name == 'row 400' && Trigger.isBefore) {
                throw new IllegalArgumentException('third chunk');
            }
            if (IdsRun.how == 'throw 400 after' && a.Name == 'row 400' && Trigger.isAfter) {
                throw new IllegalArgumentException('third chunk');
            }
        }
    }
}
