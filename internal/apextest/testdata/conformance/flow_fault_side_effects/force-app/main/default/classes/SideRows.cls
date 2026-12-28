public without sharing class SideRows {
    static List<Account> rows(String tag, List<String> names, Boolean stored) {
        List<Account> out = new List<Account>();
        for (String n : names) out.add(new Account(Name = tag + n));
        if (stored) {
            SideLog.armed = false;
            List<String> real = new List<String>();
            for (Integer i = 0; i < out.size(); i++) { real.add(out[i].Name); out[i].Name = 'seed' + i; }
            insert out;
            for (Integer i = 0; i < out.size(); i++) out[i].Name = real[i];
            if (tag.startsWith('del')) update out;
            SideLog.armed = true;
        }
        return out;
    }
    static String ids(List<Account> accounts) {
        String out = '';
        for (Account a : accounts) out += a.Id == null ? 'n' : 'i';
        return out;
    }
    public static String collection(String flowName) {
        List<Account> input = rows(flowName, new List<String>{'a', 'b', 'c'}, false);
        Flow.Interview f = Flow.Interview.createInterview(flowName, new Map<String,Object>{'chosen' => input});
        SideLog.events = '';
        String result = 'done';
        try { f.start(); } catch (Exception e) { result = SideLog.failure(e); }
        String out = result + ' caller ' + ids(input);
        if (flowName == 'MakeRows') out += ' flow ' + ids((List<Account>)f.getVariableValue('chosen'));
        return out + ' left ' + [SELECT count() FROM Account WHERE Name LIKE :(flowName + '%')] + SideLog.events;
    }
    public static String single() {
        Account input = new Account(Name = 'oneA');
        Flow.Interview f = Flow.Interview.createInterview('MakeOne', new Map<String,Object>{'one' => input});
        f.start();
        Account got = (Account)f.getVariableValue('one');
        return 'caller ' + (input.Id == null ? 'n' : 'i') + ' flow ' + (got.Id == null ? 'n' : 'i');
    }
    public static String edge(String flowName, String word) {
        String tag = (flowName.startsWith('Delete') ? 'del' : flowName.startsWith('Update') ? 'upd' : 'cre') + word;
        List<Account> input = rows(tag, new List<String>{'a', word, 'c'}, !flowName.startsWith('Create'));
        if (!flowName.startsWith('Create')) for (Account a : input) a.Description = 'edited';
        Flow.Interview f = Flow.Interview.createInterview(flowName, new Map<String,Object>{'chosen' => input});
        SideLog.events = '';
        Integer statements = Limits.getDmlStatements();
        Integer written = Limits.getDmlRows();
        String result;
        try { f.start(); result = (String)f.getVariableValue('seen'); } catch (Exception e) { result = SideLog.failure(e); }
        String used = ' dml ' + (Limits.getDmlStatements() - statements) + ' rows ' + (Limits.getDmlRows() - written);
        String stored = '';
        for (Account a : [SELECT Name, Description FROM Account WHERE Name LIKE :(tag.substring(0, 3) + '%') OR Name LIKE 'seed%' ORDER BY Name]) {
            stored += ' ' + a.Name.right(1) + (a.Description == null ? '-' : 'e');
        }
        return result + used + ' ids ' + ids(input) + ' stored' + stored + SideLog.events;
    }
    static List<Case> cases(String kind, List<String> words) {
        List<Case> out = new List<Case>();
        List<Account> parents = new List<Account>();
        for (String w : words) parents.add(new Account(Name = 'p' + w));
        SideLog.armed = false;
        insert parents;
        List<Contact> people = new List<Contact>();
        for (Integer i = 0; i < words.size(); i++) people.add(new Contact(LastName = 'person', Email = 'person' + i + '@example.com', AccountId = parents[i].Id));
        insert people;
        SideLog.armed = true;
        for (Integer i = 0; i < words.size(); i++) out.add(new Case(Subject = kind + words[i], AccountId = parents[i].Id, ContactId = people[i].Id));
        return out;
    }
    static String after(String kind) {
        String out = ' cases ' + [SELECT count() FROM Case WHERE Subject LIKE :(kind + '%')];
        out += ' after ' + [SELECT count() FROM Task WHERE Subject = 'after'] + ' recover ' + [SELECT count() FROM Task WHERE Subject = 'recover'];
        out += ' marks ' + [SELECT count() FROM Contact WHERE LastName = 'mark'];
        if (kind == 'mail' || kind == 'post') out += ' mails ' + [SELECT count() FROM EmailMessage];
        return out + SideLog.events;
    }
    public static String one(String kind, String word) {
        List<Case> input = cases(kind, new List<String>{word});
        SideLog.events = '';
        String result = 'done';
        try { insert input; } catch (Exception e) { result = SideLog.failure(e); }
        return result + after(kind);
    }
    public static String many(String kind, String word) {
        List<Case> input = cases(kind, new List<String>{'first', word, 'last'});
        SideLog.events = '';
        String result;
        try { result = SideLog.results(Database.insert(input, false)); } catch (Exception e) { result = SideLog.failure(e); }
        return result + after(kind);
    }
    public static String custom(Boolean all) {
        List<Contact> people = new List<Contact>{new Contact(LastName = 'x1'), new Contact(LastName = 'x2'), new Contact(LastName = 'x3')};
        insert people;
        people[1].Department = 'refuse';
        people[0].Department = 'keep';
        people[2].Department = 'keep';
        String result;
        try {
            if (all) { update people; result = 'done'; }
            else result = SideLog.results(Database.update(people, false));
        } catch (Exception e) { result = SideLog.failure(e); }
        return result + ' kept ' + [SELECT count() FROM Contact WHERE Department = 'keep'];
    }
    public static String self(List<String> names, Boolean partial) {
        List<Account> input = new List<Account>();
        for (String n : names) input.add(new Account(Name = n));
        SideLog.events = '';
        String result;
        try {
            if (partial) result = SideLog.results(Database.insert(input, false));
            else { insert input; result = 'done'; }
        } catch (Exception e) { result = SideLog.failure(e); }
        String stored = '';
        for (Account a : [SELECT Name, Description, Site FROM Account ORDER BY Name]) stored += ' ' + a.Name + '/' + a.Description + '/' + a.Site;
        return result + stored + SideLog.events;
    }
}
