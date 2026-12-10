@IsTest
private class FieldReadProbe {
    @IsTest static void accountNull() {
        Schema.SObjectField field = null;
        new Account().get(field);
    }

    @IsTest static void contactNull() {
        Schema.SObjectField field = null;
        new Contact().get(field);
    }

    @IsTest static void accountControl() {
        Account row = new Account(Name = 'sample');
        System.assertEquals('sample', row.get(Account.Name));
    }

    @IsTest static void contactControl() {
        Contact row = new Contact(LastName = 'sample');
        System.assertEquals('sample', row.get(Contact.LastName));
    }
}
