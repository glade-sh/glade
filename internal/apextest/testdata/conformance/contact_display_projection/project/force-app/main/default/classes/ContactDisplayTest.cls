@IsTest
private class ContactDisplayTest {
    private class DisplayRow {
        Id id;
        String name;

        DisplayRow(Contact row) {
            id = row.Id;
            name = row.Account?.Name;
        }
    }

    private static List<Contact> selectRows(Id typeId) {
        return [SELECT Id, Name, Account.Name FROM Contact WHERE RecordTypeId = :typeId];
    }

    private static Map<String, Object> selectedRelationship() {
        Map<String, Schema.RecordTypeInfo> types = Contact.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
        Id selected = types.get('DisplaySelected').getRecordTypeId();
        Id other = types.get('DisplayOther').getRecordTypeId();
        System.assertNotEquals(selected, other);

        Account parent = new Account(Name = 'Display Name');
        insert parent;
        Contact recipient = new Contact(LastName = 'Recipient', AccountId = parent.Id, RecordTypeId = selected);
        Contact excluded = new Contact(LastName = 'Other', AccountId = parent.Id, RecordTypeId = other);
        insert new List<Contact>{ recipient, excluded };

        Contact byId = [SELECT Id, Account.Name FROM Contact WHERE Id = :recipient.Id];
        Map<String, Object> display = new Map<String, Object>{'id' => byId.Id, 'name' => byId.Account.Name};
        System.assertEquals('Display Name', display.get('name'));
        System.assertEquals(recipient.Id, display.get('id'));

        List<Contact> rows = selectRows(selected);
        System.assertEquals(1, rows.size());
        Contact row = rows[0];
        DisplayRow dto = new DisplayRow(row);
        System.assertEquals(recipient.Id, row.Id);
        System.assertEquals('Recipient', row.Name);
        System.assertEquals('Display Name', row.Account.Name);
        System.assertEquals(row.Id, dto.id);
        System.assertEquals('Display Name', dto.name);

        List<Contact> others = selectRows(other);
        System.assertEquals(1, others.size());
        System.assertEquals(excluded.Id, others[0].Id);
        return new Map<String, Object>{
            'selectedCount' => rows.size(), 'selectedIdMatches' => row.Id == recipient.Id,
            'sourceName' => row.Name, 'relationshipName' => row.Account.Name,
            'dtoIdMatches' => dto.id == recipient.Id, 'dtoName' => dto.name,
            'byIdName' => display.get('name'), 'byIdMatches' => display.get('id') == recipient.Id,
            'otherCount' => others.size(), 'otherIdMatches' => others[0].Id == excluded.Id
        };
    }

    private static Map<String, Object> missingRelationship() {
        Id selected = Contact.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName()
            .get('DisplaySelected').getRecordTypeId();
        Contact recipient = new Contact(LastName = 'Unlinked', RecordTypeId = selected);
        insert recipient;

        List<Contact> rows = [SELECT Id, Name, Account.Name FROM Contact
                              WHERE RecordTypeId = :selected AND Id = :recipient.Id];
        System.assertEquals(1, rows.size());
        Contact row = rows[0];
        DisplayRow dto = new DisplayRow(row);
        System.assertEquals(recipient.Id, row.Id);
        System.assertEquals('Unlinked', row.Name);
        System.assertEquals(null, row.Account);
        System.assertEquals(row.Id, dto.id);
        System.assertEquals(null, dto.name);
        return new Map<String, Object>{
            'selectedCount' => rows.size(), 'selectedIdMatches' => row.Id == recipient.Id,
            'sourceName' => row.Name, 'relationshipName' => row.Account?.Name,
            'dtoIdMatches' => dto.id == recipient.Id, 'dtoName' => dto.name
        };
    }

    @IsTest
    static void observe() {
        Map<String, Object> observation = new Map<String, Object>();
        observation.put('related', selectedRelationship());
        observation.put('unlinked', missingRelationship());
        observation.put('dynamic', ContactDisplayProbe.observe());
        System.assert(false, 'OBS|' + JSON.serialize(observation));
    }
}
