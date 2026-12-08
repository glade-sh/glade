public class NRvRollupControl {
    public static NRvRollParent__c insertAndRead() {
        NRvRollParent__c parent = new NRvRollParent__c(Name = 'NRv rollup control');
        insert as system parent;
        NRvRollChild__c child = new NRvRollChild__c(Name = 'NRv rollup child', Parent__c = parent.Id,
            CurrencyZero__c = 2, CurrencyTwo__c = 1.25, CurrencyThree__c = 1.125,
            PercentSum__c = 12.375, NumberSum__c = 1.234);
        insert as system child;
        return [SELECT CurrencyZero__c, CurrencyTwo__c, CurrencyThree__c, PercentSum__c, NumberSum__c
            FROM NRvRollParent__c WHERE Id = :parent.Id WITH SYSTEM_MODE];
    }
}
