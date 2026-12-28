@IsTest private class BxSumTest {
    static void run(String tag, Boolean between, Boolean all, Decimal first, Decimal second) {
        Bx_Inv__c inv = new Bx_Inv__c(Name = 'i'); insert inv;
        Bx_Line__c x = new Bx_Line__c(Name = 'x', Inv__c = inv.Id, Amount__c = 2), y = new Bx_Line__c(Name = 'y', Inv__c = inv.Id, Amount__c = 2);
        insert new List<Bx_Line__c>{ x, y };
        Account a = new Account(Name = 'mid'); insert a;
        List<SObject> l = new List<SObject>{ new Bx_Line__c(Id = x.Id, Amount__c = first) };
        if (between) l.add(a);
        l.add(new Bx_Line__c(Id = y.Id, Amount__c = second));
        Bx.step(tag, 'update', l, all);
    }
    @IsTest static void totals() {
        for (Boolean all : new List<Boolean>{ true, false }) {
            run('split upFirst', true, all, 3, 1);
            run('split downFirst', true, all, 1, 3);
            run('joined upFirst', false, all, 3, 1);
        }
        Bx.done();
    }
}
