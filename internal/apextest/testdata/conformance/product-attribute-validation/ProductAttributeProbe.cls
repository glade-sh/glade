@IsTest private class ProductAttributeProbe {
    @IsTest static void missingPicklist() {
        AttributePicklist choices = makePicklist();
        insert new AttributeDefinition(Name = 'Control', Label = 'Control', DeveloperName = 'Control', DataType = 'Picklist', PicklistId = choices.Id);
        observe(Database.insert(new AttributeDefinition(Name = 'Missing', Label = 'Missing', DeveloperName = 'Missing', DataType = 'Picklist'), false));
    }

    @IsTest static void unexpectedPicklist() {
        AttributePicklist choices = makePicklist();
        insert new AttributeDefinition(Name = 'Control', Label = 'Control', DeveloperName = 'Control', DataType = 'Text');
        observe(Database.insert(new AttributeDefinition(Name = 'Unexpected', Label = 'Unexpected', DeveloperName = 'Unexpected', DataType = 'Text', PicklistId = choices.Id), false));
    }

    @IsTest static void unexpectedUnit() {
        UnitOfMeasure unit = new UnitOfMeasure(Name = 'Synthetic unit', Type = 'Synthetic', UnitCode = 'syn');
        insert unit;
        insert new AttributeDefinition(Name = 'Control', Label = 'Control', DeveloperName = 'Control', DataType = 'Number', UnitOfMeasureId = unit.Id);
        observe(Database.insert(new AttributeDefinition(Name = 'Unexpected', Label = 'Unexpected', DeveloperName = 'Unexpected', DataType = 'Text', UnitOfMeasureId = unit.Id), false));
    }

    private static AttributePicklist makePicklist() {
        AttributePicklist choices = new AttributePicklist(Name = 'Choices', Code = 'Choices');
        insert choices;
        return choices;
    }

    private static void observe(Database.SaveResult result) {
        Map<String, Object> observation = new Map<String, Object>();
        if (!result.isSuccess()) {
            Database.Error err = result.getErrors()[0];
            observation.put('statusCode', String.valueOf(err.getStatusCode()));
            observation.put('message', err.getMessage());
            observation.put('fields', err.getFields());
        }
        System.assert(false, 'DML_OBSERVATION|' + JSON.serialize(observation));
    }
}
