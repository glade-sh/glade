trigger PIReviewParentRename on Account (before insert, after insert) {
    if (Trigger.isBefore) {
        if (Trigger.size == 1 && Trigger.new[0].Name == 'PI retry survivor') {
            Trigger.new[0].addError('reject survivor on retry');
        }
        for (Account row : Trigger.new) {
            if (row.Name == 'PI duplicate middle') row.Name = 'PI duplicate middle trigger';
        }
    } else {
        List<Account> renamed = new List<Account>();
        for (Account row : Trigger.new) {
            if (row.Name == 'PI review original') {
                renamed.add(new Account(Id = row.Id, Name = 'PI review renamed'));
            }
        }
        if (!renamed.isEmpty()) update as system renamed;
    }
}
