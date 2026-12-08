@IsTest
private class GladeCcyRateObservation {

    // Observation only. The org seeds USD as its only active currency; GBP
    // has no CurrencyType rate. This probe settles how an unresolvable
    // ISO-coded currency literal behaves in a root WHERE versus a child
    // subquery WHERE: a rejection, a returned-row count, or a silent
    // no-match. The valid-rate control runs the same shapes with USD so an
    // error can be attributed to the missing rate and not the query shape.
    // No expected answer is asserted; the failing assertion carries the
    // observation out through the test-runner message channel.
    private static String accounts(List<Account> rows) {
        List<String> parts = new List<String>();
        for (Account row : rows) {
            parts.add(row.Name + ':' + row.CurrencyIsoCode + ':' + String.valueOf(row.AnnualRevenue));
        }
        return String.join(parts, ',');
    }

    @IsTest
    static void controlRootValidRate() {
        String observed;
        try {
            insert new Account(Name = 'fo2-root', AnnualRevenue = 6000, CurrencyIsoCode = 'USD');
            List<Account> matched = Database.query('SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name = \'fo2-root\' AND AnnualRevenue > USD1000');
            observed = 'ROWS=' + matched.size() + '[' + accounts(matched) + ']';
        } catch (Exception e) {
            observed = 'EXCEPTION:' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'FO2_OBS|probe=rootUsdControl|' + observed);
    }

    @IsTest
    static void unknownRootMissingRate() {
        String observed;
        try {
            insert new Account(Name = 'fo2-root-gbp', AnnualRevenue = 6000, CurrencyIsoCode = 'USD');
            List<Account> matched = Database.query('SELECT Name, CurrencyIsoCode, AnnualRevenue FROM Account WHERE Name = \'fo2-root-gbp\' AND AnnualRevenue > GBP1000');
            observed = 'ROWS=' + matched.size() + '[' + accounts(matched) + ']';
        } catch (Exception e) {
            observed = 'EXCEPTION:' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'FO2_OBS|probe=rootGbpUnknown|' + observed);
    }

    @IsTest
    static void controlSubqueryValidRate() {
        String observed;
        try {
            Account parent = new Account(Name = 'fo2-sub', AnnualRevenue = 6000, CurrencyIsoCode = 'USD');
            insert parent;
            insert new Opportunity(Name = 'fo2-sub-opp', StageName = 'Closed Won', CloseDate = Date.today(), Amount = 4500, CurrencyIsoCode = 'USD', AccountId = parent.Id);
            List<Account> parents = Database.query('SELECT (SELECT Amount FROM Opportunities WHERE Amount > USD1000) FROM Account WHERE Name = \'fo2-sub\'');
            Integer subRows = parents.isEmpty() ? -1 : parents[0].Opportunities.size();
            observed = 'PARENTS=' + parents.size() + '|INNER_ROWS=' + subRows;
        } catch (Exception e) {
            observed = 'EXCEPTION:' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'FO2_OBS|probe=subUsdControl|' + observed);
    }

    @IsTest
    static void unknownSubqueryMissingRate() {
        String observed;
        try {
            Account parent = new Account(Name = 'fo2-sub-gbp', AnnualRevenue = 6000, CurrencyIsoCode = 'USD');
            insert parent;
            insert new Opportunity(Name = 'fo2-sub-gbp-opp', StageName = 'Closed Won', CloseDate = Date.today(), Amount = 4500, CurrencyIsoCode = 'USD', AccountId = parent.Id);
            List<Account> parents = Database.query('SELECT (SELECT Amount FROM Opportunities WHERE Amount > GBP1000) FROM Account WHERE Name = \'fo2-sub-gbp\'');
            Integer subRows = parents.isEmpty() ? -1 : parents[0].Opportunities.size();
            observed = 'PARENTS=' + parents.size() + '|INNER_ROWS=' + subRows;
        } catch (Exception e) {
            observed = 'EXCEPTION:' + e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'FO2_OBS|probe=subGbpUnknown|' + observed);
    }
}
