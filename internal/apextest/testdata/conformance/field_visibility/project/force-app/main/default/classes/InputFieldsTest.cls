@IsTest private class InputFieldsTest {
    @IsTest static void fields() {
        Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
        List<String> notes = new List<String>();
        for (String pair : new List<String>{'DigitalSignature.CurrencyIsoCode','DigitalSignature.DocumentContentType','OrgWideEmailAddress.Purpose','LiveChatSensitiveDataRule.ActionType','Skill.DeveloperName','Account.Type','Account.CurrencyIsoCode','ConsumptionRate.PricingMethod'}) {
            String objectName = pair.substringBefore('.');
            Schema.SObjectType token = types.get(objectName);
            String line = pair + ' ' + (types.get(objectName.toLowerCase()) != null);
            if (token != null) {
                Schema.DescribeSObjectResult d = token.getDescribe();
                line += ' ' + d.isCreateable();
                Schema.SObjectField field = d.fields.getMap().get(pair.substringAfter('.'));
                if (field != null) {
                    Schema.DescribeFieldResult f = field.getDescribe();
                    line += ' ' + f.getType() + ' ' + f.isCreateable() + ' ' + f.isNillable() + ' ' + f.isDefaultedOnCreate();
                } else line += ' missing';
            } else line += ' absent';
            notes.add(line);
        }
        System.assert(false, 'OBS|' + String.join(notes, ' / '));
    }
}
