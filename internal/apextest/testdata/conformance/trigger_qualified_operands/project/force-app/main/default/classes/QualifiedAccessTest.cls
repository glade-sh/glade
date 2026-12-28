@IsTest private class QualifiedAccessTest {
    @IsTest static void plain() { insert new Contact(LastName='plain'); }
    @IsTest static void first() { insert new Contact(LastName='first'); }
    @IsTest static void reverseOrder() { insert new Contact(LastName='reverseOrder'); }
    @IsTest static void readNumber() { insert new Contact(LastName='readNumber'); }
    @IsTest static void copyValue() { insert new Contact(LastName='copyValue'); }
    @IsTest static void readAfterCopy() { insert new Contact(LastName='readAfterCopy'); }
    @IsTest static void bareReceiver() { insert new Contact(LastName='bareReceiver'); }
    @IsTest static void writeOnly() { insert new Contact(LastName='writeOnly'); }
    @IsTest static void writeRead() { insert new Contact(LastName='writeRead'); }
    @IsTest static void writeNumber() { insert new Contact(LastName='writeNumber'); }
    @IsTest static void addNumber() { insert new Contact(LastName='addNumber'); }
    @IsTest static void postNumber() { insert new Contact(LastName='postNumber'); }
    @IsTest static void plainBind() { insert new Contact(LastName='plainBind'); }
    @IsTest static void bindText() { insert new Contact(LastName='bindText'); }
    @IsTest static void bindNumber() { insert new Contact(LastName='bindNumber'); }
    @IsTest static void bindInList() { insert new Contact(LastName='bindInList'); }
    @IsTest static void numberChanges() {
        Account a = new Account(Name = 'n');
        insert a;
        System.assertEquals('44', [SELECT Description FROM Account WHERE Id = :a.Id].Description);
    }
}
