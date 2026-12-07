public class OrderFilterSeed {
    public static void insertRows(List<Integer> sequence) {
        List<String> names = new List<String>{
            'A mid Snow', 'B mid Elm', 'A mid Cove', 'A Vine', 'C Brook', 'A mid Glen',
            'B Stone', 'A Fern', 'A mid Twin', 'A mid Twin', 'A mid Twin',
            'A mid Twin', 'A mid Twin', 'A mid Twin'
        };
        List<String> lasts = new List<String>{
            'Alder','Ash','Amber','Acorn','Azure','Briar','Aspen',
            'Atlas','Beta','Aster','Almond','Birch','Aqua','Auburn'
        };
        List<String> firsts = new List<String>{
            'Fern','Cedar','Flint','Fennel','Fir','Fawn','Fig',
            'Clay','Flax','Frost','Finch','Coral','Flora','Fable'
        };
        Map<Integer,Account> byNumber = new Map<Integer,Account>();
        List<Account> accounts = new List<Account>();
        for (Integer i : sequence) {
            Account a = new Account(Name=names[i], Industry=Math.mod(i, 4)==0 ? 'Banking' : 'x',
                AccountNumber='r'+i, Description='r'+i);
            accounts.add(a);
            byNumber.put(i, a);
        }
        insert accounts;
        List<Contact> contacts = new List<Contact>();
        List<Opportunity> opportunities = new List<Opportunity>();
        List<Lead> leads = new List<Lead>();
        Map<Integer,Contact> people = new Map<Integer,Contact>();
        for (Integer i : sequence) {
            Id parent = byNumber.get(i < 11 ? 0 : 1).Id;
            String label = 'r'+i;
            Contact c = new Contact(LastName=lasts[i], FirstName=firsts[i], AccountId=parent,
                Department=label, Description=label);
            contacts.add(c);
            people.put(i, c);
            opportunities.add(new Opportunity(Name=lasts[i], StageName='Prospecting',
                CloseDate=Date.today(), AccountId=parent, Description=label));
            leads.add(new Lead(LastName=lasts[i], FirstName=firsts[i], Company='Order probe',
                Description=label));
        }
        insert contacts;
        insert opportunities;
        insert leads;
        List<Case> cases = new List<Case>();
        for (Integer i : sequence) {
            cases.add(new Case(Subject=lasts[i], Status='New', Origin='Phone', Description='r'+i,
                AccountId=byNumber.get(i < 11 ? 0 : 1).Id, ContactId=people.get(i < 11 ? 0 : 11).Id));
        }
        insert cases;
    }
}
