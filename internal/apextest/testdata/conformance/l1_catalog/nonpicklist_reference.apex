AttributePicklist choices = new AttributePicklist(Name = 'Available choices', Code = 'AvailableChoices');
insert choices;
Database.SaveResult outcome = Database.insert(new AttributeDefinition(
    Name = 'Text with picklist', Label = 'Text with picklist', DeveloperName = 'TextWithPicklist',
    IsActive = true, DataType = 'Text', PicklistId = choices.Id
), false);
System.assert(Database.insert(new AttributeDefinition(
    Name = 'Text without picklist', Label = 'Text without picklist', DeveloperName = 'TextWithoutPicklist',
    IsActive = true, DataType = 'Text'
), false).isSuccess());
