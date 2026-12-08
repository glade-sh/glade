@IsTest
private class SeedRuleFactoryTest {
    private class MissingProviderException extends Exception {}

    private static List<SeedRule__mdt> accountRules() {
        return [SELECT ObjectName__c, DisplayName__c FROM SeedRule__mdt WHERE ObjectName__c = 'Account'];
    }

    private static Account choose(List<SeedRule__mdt> rules, Account injected) {
        return rules.isEmpty() ? injected : new Account(Name = rules[0].DisplayName__c);
    }

    private static Account createWithProvider(List<SeedRule__mdt> rules) {
        if (!rules.isEmpty()) {
            return new Account(Name = rules[0].DisplayName__c);
        }
        Type implementation = Type.forName('OptionalAccountSeedProvider');
        if (implementation == null) {
            throw new MissingProviderException('Missing OptionalAccountSeedProvider');
        }
        Callable provider = (Callable) implementation.newInstance();
        return (Account) provider.call('createAccount', new Map<String, Object>());
    }

    @IsTest
    static void withDeployedRule() {
        List<SeedRule__mdt> rules = accountRules();
        System.assertEquals(1, rules.size());
        System.assertEquals('Account', rules[0].ObjectName__c);
        Account injected = new Account(Name = 'injected');
        Account chosen = choose(rules, injected);
        System.assertEquals('deployed', chosen.Name);
        System.assertEquals('deployed', createWithProvider(rules).Name);
    }

    @IsTest
    static void withoutDeployedRule() {
        List<SeedRule__mdt> rules = accountRules();
        System.assertEquals(0, rules.size());
        Account injected = new Account(Name = 'injected');
        Account chosen = choose(rules, injected);
        System.assertEquals('injected', chosen.Name);
        try {
            createWithProvider(rules);
            System.assert(false, 'Expected the missing provider branch');
        } catch (MissingProviderException expected) {
            System.assertEquals('Missing OptionalAccountSeedProvider', expected.getMessage());
        }
    }
}
