trigger LoadedDefaultOrigin on Account (after insert) {
    String outcome = 'saved';
    try {
        insert FinanceTransaction.SObjectType.newSObject(null, true);
    } catch (DmlException error) {
        outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
    }
    if (outcome != 'REQUIRED_FIELD_MISSING|') {
        Trigger.new[0].addError('trigger outcome ' + outcome);
    }
}
