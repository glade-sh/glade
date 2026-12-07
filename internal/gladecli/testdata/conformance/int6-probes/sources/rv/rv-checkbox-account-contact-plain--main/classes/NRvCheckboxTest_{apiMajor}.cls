@IsTest
private class NRvCheckboxTest_{apiMajor} {
    @IsTest static void productPlain() {
        read('product|plain', Schema.getGlobalDescribe().get('Product2').newSObject(), 'IsActive');
        controls();
    }
    @IsTest static void accountContactPlain() {
        read('account|plain', Schema.getGlobalDescribe().get('Account').newSObject(), 'IsDeleted');
        read('contact|plain', Schema.getGlobalDescribe().get('Contact').newSObject(), 'IsEmailBounced');
        controls();
    }
    @IsTest static void overloaded() {
        compare('product', Product2.SObjectType, 'IsActive', null);
        compare('account', Account.SObjectType, 'IsDeleted', null);
        compare('contact', Contact.SObjectType, 'IsEmailBounced', null);
        compare('account-record-type', Account.SObjectType, 'IsDeleted', namedType(Account.SObjectType));
        compare('contact-record-type', Contact.SObjectType, 'IsEmailBounced', namedType(Contact.SObjectType));
        controls();
    }
    private static Id namedType(Schema.SObjectType token) {
        return token.getDescribe().getRecordTypeInfosByDeveloperName().get('NRv_Checkbox').getRecordTypeId();
    }
    private static void compare(String label, Schema.SObjectType token, String field, Id recordType) {
        for (Boolean defaultsOn : new List<Boolean>{false, true}) {
            try {
                read(label + '|defaults=' + defaultsOn, token.newSObject(recordType, defaultsOn), field);
            } catch (Exception ex) {
                System.debug(LoggingLevel.ERROR, 'INT6|checkbox|' + label + '|defaults=' + defaultsOn
                    + '|constructor-exception=' + ex.getTypeName());
            }
        }
    }
    private static void read(String label, SObject record, String field) {
        Boolean before = record.getPopulatedFieldsAsMap().containsKey(field);
        try {
            Object value = record.get(field);
            System.debug(LoggingLevel.ERROR, 'INT6|checkbox|' + label + '|value=' + JSON.serialize(value)
                + '|before=' + before + '|after=' + record.getPopulatedFieldsAsMap().containsKey(field));
        } catch (Exception ex) {
            System.debug(LoggingLevel.ERROR, 'INT6|checkbox|' + label + '|exception=' + ex.getTypeName());
        }
    }
    private static void controls() {
        Product2 explicitValue = new Product2(IsActive = true);
        read('accept-explicit-true', explicitValue, 'IsActive');
        read('reject-unknown-field', explicitValue, 'NRvAbsent__c');
    }
}
