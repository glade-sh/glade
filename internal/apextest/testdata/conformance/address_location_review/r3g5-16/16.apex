Map<String, Object> observations = new Map<String, Object>();
SObject parcel = new Schema.Address(Id='130000000000001AAA', City='Alderfen', ParentId='001000000000001AAA');
observations.put('type', String.valueOf(parcel.getSObjectType()));
observations.put('populated', parcel.getPopulatedFieldsAsMap().get('City'));
observations.put('isSet', new List<Boolean>{parcel.isSet('City'), parcel.isSet('Street')});
try {
    parcel.putSObject('Parent', new Schema.Location(Name='Neighbor Alder'));
    SObject parent = parcel.getSObject('Parent');
    observations.put('parent', new List<Object>{parent != null, parent == null ? null : parent.get('Name')});
} catch (Exception e) {
    observations.put('parent', e.getTypeName() + ':' + e.getMessage());
}
try {
    parcel.getSObject('City');
    observations.put('badRelationship', 'accepted');
} catch (Exception e) {
    observations.put('badRelationship', e.getTypeName() + ':' + e.getMessage());
}
parcel.addError('Neighbor parcel error');
observations.put('errors', new List<Object>{parcel.hasErrors(), parcel.getErrors()[0].getMessage()});
Database.DMLOptions options = new Database.DMLOptions();
options.optAllOrNone = false;
parcel.setOptions(options);
observations.put('options', parcel.getOptions().optAllOrNone);
SObject shallow = parcel.clone(false, false, false, false);
SObject deep = parcel.clone(true, true, false, false);
observations.put('clone', new List<Object>{shallow.Id == null, shallow.get('City'), shallow.hasErrors(), deep.Id == parcel.Id, deep.get('City'), deep.hasErrors()});
return JSON.serialize(observations);
