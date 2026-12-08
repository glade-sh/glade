trigger GladeContractCodeProbe on Contract (before insert, after insert, before update, after update) {
    for (Contract row : Trigger.new) {
        GladeStatusCodeProbe.events.add('Contract/' + Trigger.operationType + '/' + row.Status + '/' + row.StatusCode);
        if (Trigger.isBefore && Trigger.isUpdate) {
            row.Status = 'In Approval Process';
            GladeStatusCodeProbe.events.add('Contract/assigned/' + row.Status + '/' + row.StatusCode);
        }
    }
}
