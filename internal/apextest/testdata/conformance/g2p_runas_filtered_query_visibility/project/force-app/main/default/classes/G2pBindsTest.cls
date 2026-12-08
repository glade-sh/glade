@IsTest
private with sharing class G2pBindsTest {
    @TestSetup static void seed() {
        G2pFix.seedUsers();
    }

    with sharing class BindsProbe extends G2pFix.Probe {
        public override Object observe(G2pFix.Seed s) {
            List<Id> accountIds = s.accountIds;
            String lastName = 'Probe Match';
            String soql = 'SELECT Id FROM Contact WHERE AccountId IN :accountIds AND LastName = :lastName ORDER BY FirstName';
            Map<String, Object> binds = new Map<String, Object>{'accountIds' => accountIds, 'lastName' => lastName};
            Map<String, Object> row = new Map<String, Object>();
            row.put('static', G2pFix.labels([SELECT Id FROM Contact WHERE AccountId IN :accountIds AND LastName = :lastName ORDER BY FirstName], s.names));
            row.put('query', G2pFix.labels(Database.query(soql), s.names));
            row.put('bindsSystemMode', G2pFix.labels(Database.queryWithBinds(soql, binds, AccessLevel.SYSTEM_MODE), s.names));
            row.put('bindsUserMode', G2pFix.labels(Database.queryWithBinds(soql, binds, AccessLevel.USER_MODE), s.names));
            return row;
        }
    }

    @IsTest static void bindsRows() {
        G2pFix.Seed s = new G2pFix.Seed();
        G2pFix.report('bindsRows', G2pFix.lifecycle(new BindsProbe(), s, G2pFix.user('G2p Reader'), 'Read'));
    }
}
