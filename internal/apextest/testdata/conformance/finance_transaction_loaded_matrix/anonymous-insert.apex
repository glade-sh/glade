String outcome = 'saved';
try {
    insert FinanceTransaction.SObjectType.newSObject(null, true);
} catch (DmlException error) {
    outcome = String.valueOf(error.getDmlType(0)) + '|' + String.join(error.getDmlFieldNames(0), ',');
}
System.debug('OBS direct ' + outcome);
System.debug('OBS without ' + LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1));
System.debug('OBS with ' + LoadedDefaultWithWriter.insertLoaded('FinanceTransaction', 2));
System.debug('OBS inherited ' + LoadedDefaultInheritedWriter.insertLoaded('FinanceTransaction', 1));
System.debug('OBS order ' + LoadedDefaultWithoutWriter.insertLoaded('Order', 1));
