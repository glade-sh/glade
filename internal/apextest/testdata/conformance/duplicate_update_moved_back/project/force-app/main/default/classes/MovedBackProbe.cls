public class MovedBackProbe {
    private String caseKey;
    private String action;
    private String route;

    public MovedBackProbe(String caseKey, String action, String route) {
        this.caseKey = caseKey;
        this.action = action;
        this.route = route;
    }

    private String email(String slot) {
        return caseKey + '-' + slot + '@example.test';
    }

    private Contact contactFor(String role, String slot) {
        return new Contact(FirstName=role, LastName='Smith', Email=email(slot),
            AssistantName=caseKey);
    }

    private Map<String, Contact> contacts() {
        Map<String, Contact> rows = new Map<String, Contact>();
        for (Contact c : [SELECT Id, FirstName, LastName, Email, Title, Description
                          FROM Contact WHERE AssistantName = :caseKey]) {
            System.assert(!rows.containsKey(c.FirstName), 'Duplicate fixture role');
            rows.put(c.FirstName, c);
        }
        return rows;
    }

    public void seed() {
        System.assert(contacts().isEmpty(), 'Use a fresh fixture for this case');
        Contact r1 = contactFor('R1', 'a');
        insert r1;
    }

    public void moveAway() {
        Contact r1 = contacts().get('R1');
        update new Contact(Id=r1.Id, Email=email('b'));
        // In the non-rule control R2 takes R1's current key. In the positive
        // control it takes a third key that R1 has never held.
        String slot = 'a';
        if (route == 'nonrule') slot = 'b';
        if (route == 'positive') slot = 'c';
        Contact r2 = contactFor('R2', slot);
        insert r2;
        if (route == 'mixed') {
            insert new List<Contact>{contactFor('R3', 'c'), contactFor('R4', 'd')};
        }
    }

    private Map<String, Object> outcome(String role, Boolean success, Database.Error[] errors) {
        List<String> codes = new List<String>();
        List<String> rules = new List<String>();
        for (Database.Error err : errors) {
            codes.add(String.valueOf(err.getStatusCode()));
            if (err instanceof Database.DuplicateError) {
                rules.add(((Database.DuplicateError)err).getDuplicateResult().getDuplicateRule());
            }
        }
        return new Map<String, Object>{'role'=>role, 'success'=>success, 'status'=>codes, 'rules'=>rules};
    }

    public void edit() {
        Map<String, Contact> rows = contacts();
        Contact r1 = rows.get('R1');
        Contact target = new Contact(Id=r1.Id, Email=email('a'));
        List<Object> outcomes = new List<Object>();
        if (route == 'upsert') {
            Database.UpsertResult res = Database.upsert(target, false);
            Map<String, Object> entry = outcome('R1', res.isSuccess(), res.getErrors());
            if (res.isSuccess()) entry.put('created', res.isCreated());
            outcomes.add(entry);
        } else {
            if (route == 'nonrule') target = new Contact(Id=r1.Id, Description='edited');
            if (route == 'positive') target.Email = email('c');
            if (route == 'flow') target = new Contact(Id=r1.Id, Title='MovedBackFlow', Description=email('a'));
            List<Contact> edits = new List<Contact>{target};
            List<String> roles = new List<String>{'R1'};
            if (route == 'swap') {
                edits.add(new Contact(Id=rows.get('R2').Id, Email=email('b')));
                roles.add('R2');
            }
            if (route == 'mixed') {
                edits.add(new Contact(Id=rows.get('R3').Id, LastName=null));
                edits.add(new Contact(Id=rows.get('R4').Id, Description='edited'));
                roles.addAll(new List<String>{'R3', 'R4'});
            }
            Database.SaveResult[] results = Database.update(edits, false);
            for (Integer i = 0; i < results.size(); i++) {
                outcomes.add(outcome(roles[i], results[i].isSuccess(), results[i].getErrors()));
            }
        }
        emit('edit', outcomes);
    }

    // Read in a new anonymous request so deferred report writes can commit.
    public void readCommitted() {
        Map<String, Contact> rows = contacts();
        Map<Id, String> roles = new Map<Id, String>();
        Map<String, Object> stored = new Map<String, Object>();
        for (Contact c : rows.values()) {
            roles.put(c.Id, c.FirstName);
            stored.put(c.FirstName, new List<String>{c.LastName, c.Email, c.Description, c.Title});
        }
        String ruleName = 'MovedBack' + action;
        DuplicateRule rule = [SELECT Id FROM DuplicateRule WHERE DeveloperName = :ruleName
                              AND SobjectType = 'Contact' AND IsActive = true];
        Set<Id> recordIds = roles.keySet();
        Map<Id, List<String>> members = new Map<Id, List<String>>();
        for (DuplicateRecordItem item : [SELECT DuplicateRecordSetId, RecordId FROM DuplicateRecordItem
                                         WHERE RecordId IN :recordIds AND DuplicateRecordSet.DuplicateRuleId = :rule.Id]) {
            if (!members.containsKey(item.DuplicateRecordSetId)) {
                members.put(item.DuplicateRecordSetId, new List<String>());
            }
            members.get(item.DuplicateRecordSetId).add(roles.get(item.RecordId));
        }
        List<String> groups = new List<String>();
        for (List<String> names : members.values()) {
            names.sort();
            groups.add(String.join(names, '+'));
        }
        groups.sort();
        emit('committed', new Map<String, Object>{'stored'=>stored, 'ruleSets'=>groups});
    }

    private void emit(String phase, Object data) {
        System.debug(LoggingLevel.ERROR, 'MOVED_BACK ' + caseKey + ' ' + phase + ' ' + JSON.serialize(data));
    }
}
