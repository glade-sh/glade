@IsTest
private class BulkChildSelectionTest {
    private static List<Contact> selectEligible(List<Contact> candidates, Set<String> eligible) {
        List<Contact> selected = new List<Contact>();
        for (Contact row : candidates) {
            if (eligible.contains(row.LastName)) {
                selected.add(row);
            }
        }
        return selected;
    }

    private static void observe(Set<String> eligible) {
        Account parent = new Account(Name = 'Batch parent');
        insert parent;
        List<Contact> candidates = new List<Contact>();
        for (Integer i = 0; i < 10; i++) {
            candidates.add(new Contact(AccountId = parent.Id, LastName = 'Row ' + i));
        }

        List<Contact> selected = selectEligible(candidates, eligible);
        List<String> labels = new List<String>();
        for (Contact row : selected) {
            labels.add(row.LastName);
        }
        Database.SaveResult[] results = Database.insert(selected, false);
        Integer successes = 0;
        for (Integer i = 0; i < results.size(); i++) {
            Database.SaveResult result = results[i];
            if (result.isSuccess()) {
                successes++;
            }
            List<String> codes = new List<String>();
            for (Database.Error issue : result.getErrors()) {
                codes.add(String.valueOf(issue.getStatusCode()));
            }
            System.debug('DML|' + labels[i] + '|' + result.isSuccess() + '|' + String.join(codes, ','));
        }

        Integer persisted = [SELECT COUNT() FROM Contact WHERE AccountId = :parent.Id];
        List<String> readback = new List<String>();
        for (Contact row : [SELECT LastName FROM Contact WHERE AccountId = :parent.Id ORDER BY LastName]) {
            readback.add(row.LastName);
        }
        System.debug('COUNTS|' + candidates.size() + '|' + selected.size() + '|' + results.size()
            + '|' + successes + '|' + (results.size() - successes) + '|' + persisted);
        System.debug('SELECTED|' + String.join(labels, ','));
        System.debug('READBACK|' + String.join(readback, ','));

        System.assertEquals(10, candidates.size());
        System.assertEquals(eligible.size(), selected.size());
        System.assertEquals(eligible, new Set<String>(labels));
        System.assertEquals(selected.size(), results.size());
        System.assertEquals(selected.size(), successes);
        System.assertEquals(eligible.size(), persisted);
        System.assertEquals(eligible, new Set<String>(readback));
    }

    @IsTest static void allEligible() {
        observe(new Set<String>{'Row 0', 'Row 1', 'Row 2', 'Row 3', 'Row 4',
            'Row 5', 'Row 6', 'Row 7', 'Row 8', 'Row 9'});
    }

    @IsTest static void twoEligible() {
        observe(new Set<String>{'Row 2', 'Row 8'});
    }
}
