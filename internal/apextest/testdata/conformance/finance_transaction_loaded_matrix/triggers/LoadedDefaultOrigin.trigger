trigger LoadedDefaultOrigin on Account (after insert) {
    String outcome = 'saved';
    try {
        insert FinanceTransaction.SObjectType.newSObject(null, true);
    } catch (DmlException error) {
        outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
    }
    String expected = Decimal.valueOf('__API__') >= 67 ? 'CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|CreationMode' : 'REQUIRED_FIELD_MISSING|';
    if (outcome != expected) {
        Trigger.new[0].addError('trigger outcome ' + outcome);
    }
}
