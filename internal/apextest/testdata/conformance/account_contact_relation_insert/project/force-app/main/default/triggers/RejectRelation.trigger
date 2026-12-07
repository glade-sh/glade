trigger RejectRelation on AccountContactRelation (after insert) {
    for (AccountContactRelation row: Trigger.new) {
        if ([SELECT LastName FROM Contact WHERE Id = :row.ContactId].LastName == 'Reject') {
            row.addError('Rejected relation');
        }
    }
}