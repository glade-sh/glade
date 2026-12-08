Savepoint baseline = Database.setSavepoint();
AttributePicklist choices = new AttributePicklist(Name='Tarn Choices', Code='TarnChoices');
insert choices;
List<AttributeDefinition> records = new List<AttributeDefinition>{
    new AttributeDefinition(Name='Tarn Number', Label='Tarn Number', DeveloperName='TarnNumber',
        IsActive=true, DataType='Number', PicklistId=choices.Id),
    new AttributeDefinition(Name='Tarn Picklist', Label='Tarn Picklist', DeveloperName='TarnPicklist',
        IsActive=true, DataType='Picklist', PicklistId=null),
    new AttributeDefinition(Name='Tarn Plain Number', Label='Tarn Plain Number', DeveloperName='TarnPlainNumber',
        IsActive=true, DataType='Number'),
    new AttributeDefinition(Name='Tarn With Choices', Label='Tarn With Choices', DeveloperName='TarnWithChoices',
        IsActive=false, DataType='Picklist', PicklistId=choices.Id)
};
List<Database.SaveResult> results = Database.insert(records, false);
List<String> labels = new List<String>{'number-with-picklist', 'picklist-with-null', 'number-without-picklist-control', 'picklist-with-lookup-control'};
for (Integer i=0; i<results.size(); i++) {
    if (results[i].isSuccess()) System.debug('R5G2|17|' + labels[i] + '|success');
    for (Database.Error failure : results[i].getErrors()) {
        System.debug('R5G2|17|' + labels[i] + '|' + failure.getStatusCode() + '|' + String.join(failure.getFields(), ',') + '|' + failure.getMessage());
    }
}
Database.rollback(baseline);
