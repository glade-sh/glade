AttributePicklist choices = new AttributePicklist(Name = 'Available choices', Code = 'AvailableChoices');
insert choices;
Database.SaveResult outcome = Database.insert(new AttributeDefinition(
    Name = 'Unconfigured picklist', Label = 'Unconfigured picklist', DeveloperName = 'UnconfiguredPicklist',
    IsActive = true, DataType = 'Picklist'
), false);
System.assert(Database.insert(new AttributeDefinition(
    Name = 'Configured picklist', Label = 'Configured picklist', DeveloperName = 'ConfiguredPicklist',
    DataType = 'Picklist', PicklistId = choices.Id
), false).isSuccess());
