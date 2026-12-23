public class FqNested {
    void a() {
        List<Account> r = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Id IN (SELECT ContactId FROM Case))];
        List<Account> s = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE Id IN (SELECT ContactId FROM Case) OR LastName = 'a')];
    }
}
