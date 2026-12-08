List<String> combined = new List<String>();
List<String> legacy = new List<String>();
for (SObject row : record.getSObjects('CombinedAttachments')) {
    Id recordId = (Id) row.get('Id');
    combined.add(backing.containsKey(recordId) ? backing.get(recordId) : 'other:' + String.valueOf(recordId).substring(0,3));
}
for (SObject row : record.getSObjects('NotesAndAttachments')) {
    Id recordId = (Id) row.get('Id');
    legacy.add(backing.containsKey(recordId) ? backing.get(recordId) : 'other:' + String.valueOf(recordId).substring(0,3));
}
System.debug('G5=' + route + ':' + JSON.serialize(new List<List<String>>{combined, legacy}));
