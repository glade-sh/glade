@IsTest
private class ChildDateRollupTest {
    @TestSetup
    static void seed() {
        ProbeParent__c parent = new ProbeParent__c(Name = 'Parent');
        insert parent;
        List<ProbeChild__c> children = new List<ProbeChild__c>();
        for (Integer day : new List<Integer>{2, 4, 1, 3}) {
            children.add(new ProbeChild__c(Name = 'Day ' + day, ProbeParent__c = parent.Id,
                Weight__c = 1, Ready__c = Datetime.newInstanceGmt(2024, 1, day, 12, 0, 0)));
        }
        insert children;
    }

    @IsTest static void clearLatest() { observe(1); }
    @IsTest static void clearLatestTwo() { observe(2); }

    private static void observe(Integer cleared) {
        Id parentId = [SELECT Id FROM ProbeParent__c LIMIT 1].Id;
        List<ProbeChild__c> children = [
            SELECT Id, Weight__c FROM ProbeChild__c WHERE ProbeParent__c = :parentId
            ORDER BY Ready__c DESC
        ];
        System.assertEquals(4, children.size());
        AggregateResult beforeDml = [
            SELECT MAX(Ready__c) latest FROM ProbeChild__c
            WHERE ProbeParent__c = :parentId AND Weight__c > 0
        ];
        children[0].Weight__c = 0;
        if (cleared == 1) {
            update new List<ProbeChild__c>{children[0]};
        } else {
            children[1].Weight__c = 0;
            update new List<ProbeChild__c>{children[0], children[1]};
        }
        Datetime triggerMax = [SELECT ObservedLatest__c FROM ProbeParent__c
            WHERE Id = :parentId].ObservedLatest__c;
        AggregateResult postDml = [
            SELECT MAX(Ready__c) latest FROM ProbeChild__c
            WHERE ProbeParent__c = :parentId AND Weight__c > 0
        ];
        Datetime direct = [SELECT Ready__c FROM ProbeChild__c
            WHERE ProbeParent__c = :parentId AND Weight__c > 0
            ORDER BY Ready__c DESC LIMIT 1].Ready__c;
        Datetime beforeMax = (Datetime) beforeDml.get('latest');
        Datetime postMax = (Datetime) postDml.get('latest');
        Datetime expected = Datetime.newInstanceGmt(2024, 1, cleared == 1 ? 3 : 2, 12, 0, 0);
        System.assertEquals(Datetime.newInstanceGmt(2024, 1, 4, 12, 0, 0), beforeMax, 'Before update');
        System.assertEquals(expected, triggerMax, 'After-update trigger MAX');
        System.assertEquals(expected, postMax, 'Post-DML MAX');
        System.assertEquals(expected, direct, 'Post-DML descending query');
        System.debug('CHILD_DATE_ROW|' + cleared + '|' + beforeMax + '|' + triggerMax + '|' + postMax + '|' + direct);
    }
}
