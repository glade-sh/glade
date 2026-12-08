public class ContactDisplayProbe {
    private class DisplayRow {
        Id id;
        String name;

        DisplayRow(SObject row, String path) {
            id = (Id) row.get('Id');
            Schema.SObjectField token = row.getSObjectType().getDescribe().fields.getMap().get(path);
            if (token != null) {
                name = (String) row.get(token);
            } else {
                List<String> fields = path.split('\\.');
                name = (String) row.getSObject(fields[0])?.get(fields[1]);
            }
        }
    }

    public static Map<String, Object> observe() {
        Id selected = Contact.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName()
            .get('DisplaySelected').getRecordTypeId();
        Account parent = new Account(Name = 'Display Name');
        insert parent;
        Contact recipient = new Contact(LastName = 'Recipient', AccountId = parent.Id, RecordTypeId = selected);
        Contact unlinked = new Contact(LastName = 'Unlinked', RecordTypeId = selected);
        insert new List<Contact>{ recipient, unlinked };
        Set<Id> ids = new Set<Id>{recipient.Id, unlinked.Id};
        List<Contact> rows = [SELECT Id, Name, Account.Name FROM Contact
                              WHERE RecordTypeId = :selected AND Id IN :ids];
        Map<Id, Contact> byId = new Map<Id, Contact>(rows);
        SObject row = byId.get(recipient.Id);
        Map<String, Schema.SObjectField> contactFields = row.getSObjectType().getDescribe().fields.getMap();
        Map<String, Schema.SObjectField> accountFields = Account.SObjectType.getDescribe().fields.getMap();
        DisplayRow plain = new DisplayRow(row, 'Name');
        DisplayRow related = new DisplayRow(row, 'Account.Name');
        DisplayRow missing = new DisplayRow(byId.get(unlinked.Id), 'Account.Name');
        return new Map<String,Object>{
            'direct' => plain.name,
            'related' => related.name,
            'relatedIdMatches' => related.id == recipient.Id,
            'unlinked' => missing.name,
            'contactGetRelated' => contactFields.get('Account.Name') != null,
            'contactHasRelated' => contactFields.containsKey('Account.Name'),
            'contactGetOwn' => contactFields.get('Contact.Name') != null,
            'accountGetOwn' => accountFields.get('Account.Name') != null,
            'accountHasOwn' => accountFields.containsKey('Account.Name'),
            'unknownPrefix' => accountFields.get('Bogus.Name') != null
        };
    }
}
