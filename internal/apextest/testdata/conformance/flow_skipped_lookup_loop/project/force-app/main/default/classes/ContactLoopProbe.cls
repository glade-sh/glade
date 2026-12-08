public class ContactLoopProbe {
    public static String observe(Boolean bypass, Boolean seed) {
        Account a = new Account(Name = bypass ? 'Flow bypass probe' : 'Flow loop probe');
        insert a;
        if (seed) {
            insert new Contact(AccountId = a.Id, LastName = 'Seed');
        }
        Integer matches = [SELECT count() FROM Contact WHERE AccountId = :a.Id];
        a.Description = 'Changed';
        String outcome = 'OK';
        try {
            update a;
        } catch (DmlException ex) {
            outcome = String.valueOf(ex.getDmlType(0));
        }
        Integer iterations = [SELECT count() FROM Contact WHERE AccountId = :a.Id AND LastName = 'Iteration'];
        Integer completions = [SELECT count() FROM Contact WHERE AccountId = :a.Id AND LastName = 'Completion'];
        return matches + '|' + outcome + '|' + iterations + '|' + completions;
    }
}
