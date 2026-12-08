Map<String, Object> observations = new Map<String, Object>();
Schema.SObjectField city = Schema.Address.City;
List<SObject> parcels = new List<SObject>{new Schema.Address(City='Willowfen')};
try {
    SObject stored = new Schema.Address(City='Stonefen', Street='17 Flint Path');
    Schema.Location parent = new Schema.Location(Name='Neighbor Parcel Parent');
    insert parent;
    stored.put('ParentId', parent.Id);
    Database.SaveResult saved = Database.insert(stored, false);
    if (saved.isSuccess()) {
        Id parcelId = saved.getId();
        parcels.add(Database.query('SELECT Id, City FROM Address WHERE Id = :parcelId'));
    } else {
        observations.put('querySetup', String.valueOf(saved.getErrors()[0].getStatusCode()));
    }
} catch (Exception e) {
    observations.put('querySetup', e.getTypeName() + ':' + e.getMessage());
}
try {
    parcels.add((Schema.Address) JSON.deserialize('{"attributes":{"type":"Address"},"City":"Brackenford"}', Schema.Address.class));
} catch (Exception e) {
    observations.put('deserialize', e.getTypeName() + ':' + e.getMessage());
}
for (SObject parcel : parcels) {
    try {
        String original = (String) parcel.get(city);
        List<Object> writes = new List<Object>{parcel.put('cItY', 'Bramblewick'), parcel.get(city),
            parcel.put(city, 'Copperford'), parcel.get('CITY')};
        try {
            parcel.put('NoSuchParcelField', 'missing');
            writes.add('missing field accepted');
        } catch (Exception e) {
            writes.add(e.getTypeName() + ':' + e.getMessage());
        }
        observations.put(original, writes);
    } catch (Exception e) {
        observations.put('writeError', e.getTypeName() + ':' + e.getMessage());
    }
}
return JSON.serialize(observations);
