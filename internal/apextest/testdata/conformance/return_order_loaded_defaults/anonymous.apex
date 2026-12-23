Account a = new Account(Name = 'Rto');
insert a;
SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
row.put('AccountId', a.Id);
Map<String, Object> populated = row.getPopulatedFieldsAsMap();
List<String> names = new List<String>(populated.keySet());
names.sort();
System.debug('OBS defaults ' + String.join(names, ','));
String obs;
try { insert row; obs = 'OK'; } catch (DmlException error) { obs = error.getDmlType(0) + '|' + error.getDmlMessage(0) + '|' + String.join(error.getDmlFieldNames(0), ','); }
System.debug('OBS insert ' + obs);
