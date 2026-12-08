Map<String, Schema.SObjectField> contactFields = Schema.SObjectType.Contact.fields.getMap();
Map<String, Schema.SObjectField> leadFields = Schema.SObjectType.Lead.fields.getMap();
List<String> observed = new List<String>();
for (String field : new List<String>{'LastName', 'GladeMissingIdentityField', 'Pronouns', 'GenderIdentity'}) {
    observed.add(String.valueOf(contactFields.containsKey(field)));
    observed.add(String.valueOf(leadFields.containsKey(field)));
}
String bits = String.join(observed, ',');
