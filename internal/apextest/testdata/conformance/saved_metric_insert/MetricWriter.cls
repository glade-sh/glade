@IsTest public without sharing class MetricWriter {
    private static SObject loadedMetric() {
        return Schema.getGlobalDescribe().get('OrgMetric').newSObject(null, true);
    }

    private static String save(List<SObject> rows) {
        try {
            insert rows;
            return 'success';
        } catch (DmlException failure) {
            return String.valueOf(failure.getDmlType(0));
        }
    }

    public static String observeInsert() {
        return save(new List<SObject>{loadedMetric()});
    }

    public static String wrongTarget() {
        SObject metric = loadedMetric();
        metric.put('LatestOrgMetricScanSummaryId', UserInfo.getUserId());
        return save(new List<SObject>{metric});
    }

    public static String mixedList() {
        List<SObject> rows = new List<SObject>{new Account(Name = 'Orchard'), loadedMetric()};
        String observed = 'success';
        try {
            insert rows;
        } catch (DmlException failure) {
            observed = String.valueOf(failure.getDmlType(0)) + '/' + failure.getDmlIndex(0);
        }
        Integer retained = [SELECT COUNT() FROM Account WHERE Name = 'Orchard'];
        System.assertEquals(retained, Database.countQuery('SELECT COUNT() FROM Account'));
        return observed + '/' + retained;
    }

    public static String nullParent() {
        Schema.SObjectType scanType = Schema.getGlobalDescribe().get('OrgMetricScanSummary');
        List<SObject> rows = new List<SObject>();
        for (Integer i = 0; i < 2; i++) {
            SObject scan = scanType.newSObject(null, true);
            scan.put('OrgMetricId', null);
            rows.add(scan);
        }
        return save(rows);
    }

    public static String blankTyped() {
        List<OrgMetric> rows = new List<OrgMetric>{new OrgMetric()};
        try {
            insert rows;
            return 'success';
        } catch (DmlException failure) {
            return String.valueOf(failure.getDmlType(0));
        }
    }
}
