@IsTest
private class SelectorCopyTest {
    private virtual class Selector {
        public virtual List<Contact> find(Schema.FieldSet fields, Id parent) {
            System.assert(false, 'Expected the injected selector');
            return null;
        }
    }

    private class RegisteredSelector extends Selector {
        private Schema.FieldSet expectedFields;
        private Id expectedParent;
        private List<Contact> registered;
        private Integer calls = 0;
        private Boolean fieldsMatched;
        private Boolean parentMatched;

        private void registerResult(Schema.FieldSet fields, Id parent, List<Contact> value) {
            expectedFields = fields;
            expectedParent = parent;
            registered = value;
        }

        public override List<Contact> find(Schema.FieldSet fields, Id parent) {
            calls++;
            fieldsMatched = fields == expectedFields;
            parentMatched = parent == expectedParent;
            System.assert(fieldsMatched && parentMatched, 'Unregistered argument pair');
            return registered;
        }
    }

    private static String element(Contact item) {
        return item == null ? 'null' : item.LastName;
    }

    private static String contents(List<Contact> items) {
        if (items == null) {
            return 'null';
        }
        List<String> values = new List<String>();
        for (Integer i = 0; i < items.size(); i++) {
            values.add(element(items[i]));
        }
        return items.size() + '[' + String.join(values, ',') + ']';
    }

    private static String iteration(List<Contact> items) {
        List<String> visits = new List<String>();
        try {
            for (Contact item : items) {
                visits.add(element(item));
            }
            return visits.size() + '[' + String.join(visits, ',') + ']';
        } catch (Exception e) {
            return visits.size() + ' visits, ' + e.getTypeName() + ': ' + e.getMessage();
        }
    }

    private static void observe(List<Contact> registered, Boolean assertEmpty) {
        Id parentId = '001'.rightPad(15, '0');
        RegisteredSelector injected = new RegisteredSelector();
        injected.registerResult(null, parentId, registered);
        Selector selector = injected;
        List<Contact> queried = selector.find(null, parentId);
        if (assertEmpty) {
            System.assertNotEquals(null, queried);
            System.assertEquals(0, queried.size());
        }
        Object returned = queried;
        List<String> row = new List<String>{
            String.valueOf(injected.calls), String.valueOf(injected.fieldsMatched),
            String.valueOf(injected.parentMatched),
            returned == null ? 'null' : String.valueOf(returned instanceof List<Contact>),
            contents(queried), iteration(queried)
        };
        try {
            List<Contact> copied = new List<Contact>(queried);
            if (assertEmpty) {
                System.assertEquals(0, copied.size());
            }
            row.add(contents(copied));
            row.add(iteration(copied));
        } catch (Exception e) {
            if (assertEmpty) {
                throw e;
            }
            row.add(e.getTypeName() + ': ' + e.getMessage());
            row.add('no copy');
        }
        System.assert(false, 'OBS|' + String.join(row, '|'));
    }

    @IsTest static void emptyList() {
        observe(new List<Contact>(), true);
    }

    @IsTest static void oneContact() {
        observe(new List<Contact>{new Contact(LastName = 'Sample')}, false);
    }

    @IsTest static void nullElement() {
        observe(new List<Contact>{null}, false);
    }

    @IsTest static void nullReturn() {
        observe(null, false);
    }
}
