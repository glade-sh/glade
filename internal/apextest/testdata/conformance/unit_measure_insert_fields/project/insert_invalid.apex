List<String> results = new List<String>();
SObject unit = Schema.getGlobalDescribe().get('UnitOfMeasure').newSObject();
unit.put('Name', 'Synthetic Unit');
unit.put('UnitCode', 'su');
unit.put('Type', 'UnknownUnitKind');
Database.SaveResult result = Database.insert(unit, false);
if (result.isSuccess()) {
    Id inserted = result.getId();
    results.add('inserted=' + Database.query('SELECT Type FROM UnitOfMeasure WHERE Id = :inserted')[0].get('Type'));
} else {
    Database.Error error = result.getErrors()[0];
    results.add(String.valueOf(error.getStatusCode()));
    results.add(error.getMessage());
}
System.assert(false, 'OBS|' + String.join(results, '|'));
