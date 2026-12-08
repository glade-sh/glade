@IsTest
private class GroupedLimitTest {
    @IsTest static void forwardOrder() { observe(false); }
    @IsTest static void reverseOrder() { observe(true); }

    private static void observe(Boolean backwards) {
        List<Account> accounts = new List<Account>();
        List<String> keys = new List<String>{'Energy', null, 'Banking', 'Technology'};
        for (Integer n = 0; n < 27; n++) {
            Integer i = Math.mod((backwards ? 26 - n : n) * 11 + 5, 27);
            accounts.add(new Account(Name = 'Firm' + i, Industry = keys[Math.mod(i, 4)]));
        }
        insert accounts;
        for (Integer repeat = 1; repeat <= 3; repeat++) {
            String result;
            try {
                List<AggregateResult> rows = Database.query(
                    'SELECT Industry, COUNT(Id) FROM Account GROUP BY Industry LIMIT -1');
                result = 'rows=' + rows.size();
            } catch (QueryException e) {
                result = e.getTypeName() + ': ' + e.getMessage();
            }
            System.debug('GROUP|negativeLimit|' + repeat + '|' + result);
        }
    }
}
