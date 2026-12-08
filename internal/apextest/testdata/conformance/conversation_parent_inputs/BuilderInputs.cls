@IsTest private class BuilderInputs {
    @IsTest static void observe() {
        Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
        for (String obj : new List<String>{'Account', 'Conversation', 'ConversationEntry', 'ConversationParticipant', 'LiveChatVisitor', 'MessagingEndUser'}) {
            Schema.SObjectType token = types.get(obj);
            Schema.DescribeSObjectResult objDescribe = token.getDescribe();
            Map<String,Schema.SObjectField> fields = objDescribe.fields.getMap();
            List<String> names = new List<String>(fields.keySet());
            if (obj == 'Account') names = new List<String>{'Name', 'ParentId', 'MissingCaptureControl__c'};
            names.sort();
            SObject seed = token.newSObject(null, true);
            List<String> inputs = new List<String>();
            for (String name : names) {
                Schema.SObjectField field = fields.get(name);
                if (field == null) continue;
                Schema.DescribeFieldResult d = field.getDescribe();
                if (d.isCreateable() && !d.isNillable() && !d.isDefaultedOnCreate() && seed.get(d.getName()) == null) {
                    inputs.add(d.getName() + '=' + String.valueOf(d.getType()));
                }
            }
            System.debug(obj + '/' + objDescribe.isAccessible() + '/' + objDescribe.isCreateable() + '/' + objDescribe.isQueryable() + '/' + String.join(inputs, ','));
        }

        Schema.SObjectType token = Schema.getGlobalDescribe().get('ConversationEntry');
        Schema.SObjectField field = token.getDescribe().fields.getMap().get('HasAttachments');
        Schema.DescribeFieldResult info = field.getDescribe();
        SObject unloaded = token.newSObject(null, false);
        SObject loaded = token.newSObject(null, true);
        System.debug('SEED/' + JSON.serialize(new List<Object>{
            info.isDefaultedOnCreate(), info.getDefaultValue(),
            unloaded.get('HasAttachments'), loaded.get('HasAttachments'),
            unloaded.getPopulatedFieldsAsMap().containsKey('HasAttachments'),
            loaded.getPopulatedFieldsAsMap().containsKey('HasAttachments')
        }));
    }
}
