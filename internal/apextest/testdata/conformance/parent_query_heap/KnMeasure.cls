@IsTest
private class KnMeasure {
    private static List<Object> held = new List<Object>();

    // The names of a record's fields as Apex gets them, and the record.
    private static void hold(SObject record) {
        List<String> names = new List<String>();
        for (String name : record.getPopulatedFieldsAsMap().keySet()) {
            names.add(name);
        }
        held.add(names);
        held.add(record);
    }

    private static KnVisit__c visit() {
        KnVisit__c v = (KnVisit__c) KnVisit__c.SObjectType.newSObject(null, true);
        v.put('NAME', 'one');
        v.put('place__latitude__s', 1.5);
        v.put('PLACE__LONGITUDE__S', 2.5);
        return v;
    }


    private static void seed(Integer n, Boolean shared, Integer width) {
        List<KnSite__c> sites = new List<KnSite__c>();
        List<KnVisit__c> rows = new List<KnVisit__c>();
        for(Integer i=0;i<(shared ? 1 : n);i++) sites.add(new KnSite__c(Name='Site',Mood__c='Good',Detail__c='x'.repeat(width)));
        insert as system sites;
        for(Integer i=0;i<n;i++) {
            KnVisit__c v=visit();
            v.Site__c=sites[shared ? 0 : i].Id;
            rows.add(v);
        }
        insert as system rows;
    }
    private static void readRows(String q, Boolean asList, Boolean onlyRows) {
        List<SObject> results;
        Integer b=Limits.getHeapSize();
        if (asList) {
            results=Database.query(q, AccessLevel.SYSTEM_MODE);
            held.add(results);
        } else {
            for(SObject row : Database.query(q, AccessLevel.SYSTEM_MODE)) {
                if(onlyRows) held.add(row);
                else {
                    hold(row);
                    hold(row.getSObject('site__r'));
                }
            }
        }
        Integer a=Limits.getHeapSize();
        held.add(b);
        held.add(a);
    }
    private static void probe(Integer n, Boolean shared, Integer width, String q, Boolean asList, Boolean onlyRows) {
        seed(n,shared,width);
        readRows(q,asList,onlyRows);
        Integer done=Limits.getHeapSize();
        System.assert(false,'H|'+held[held.size()-2]+'|'+held[held.size()-1]+'|'+done);
    }
    @IsTest static void control() {
        seed(3,true,4);
        List<SObject> rows=Database.query('SELECT Site__r.Name FROM KnVisit__c', AccessLevel.SYSTEM_MODE);
        System.assertEquals(3, rows.size());
        System.assertEquals('Site',rows[0].getSObject('Site__r').get('Name'));
    }
    @IsTest static void Parents1Shared0List() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Shared0Loop() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Shared0Rows() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents1Shared4List() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Shared4Loop() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Shared4Rows() { probe(1,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents1Shared100List() { probe(1,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Shared100Loop() { probe(1,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Shared100Rows() { probe(1,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents1Distinct0List() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Distinct0Loop() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Distinct0Rows() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents1Distinct4List() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Distinct4Loop() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Distinct4Rows() { probe(1,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents1Distinct100List() { probe(1,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents1Distinct100Loop() { probe(1,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents1Distinct100Rows() { probe(1,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Shared0List() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Shared0Loop() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Shared0Rows() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Shared4List() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Shared4Loop() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Shared4Rows() { probe(3,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Shared100List() { probe(3,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Shared100Loop() { probe(3,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Shared100Rows() { probe(3,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Distinct0List() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Distinct0Loop() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Distinct0Rows() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Distinct4List() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Distinct4Loop() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Distinct4Rows() { probe(3,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents3Distinct100List() { probe(3,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents3Distinct100Loop() { probe(3,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents3Distinct100Rows() { probe(3,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Shared0List() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Shared0Loop() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Shared0Rows() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Shared4List() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Shared4Loop() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Shared4Rows() { probe(20,true,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Shared100List() { probe(20,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Shared100Loop() { probe(20,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Shared100Rows() { probe(20,true,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Distinct0List() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Distinct0Loop() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Distinct0Rows() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Distinct4List() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Distinct4Loop() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Distinct4Rows() { probe(20,false,4,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Parents20Distinct100List() { probe(20,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Parents20Distinct100Loop() { probe(20,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Parents20Distinct100Rows() { probe(20,false,100,'SELECT Id, site__r.NAME, SITE__R.OwnerId, owner.name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Shared0List() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Shared0Loop() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Shared0Rows() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Shared4List() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Shared4Loop() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Shared4Rows() { probe(1,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Shared100List() { probe(1,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Shared100Loop() { probe(1,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Shared100Rows() { probe(1,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Distinct0List() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Distinct0Loop() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Distinct0Rows() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Distinct4List() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Distinct4Loop() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Distinct4Rows() { probe(1,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels1Distinct100List() { probe(1,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels1Distinct100Loop() { probe(1,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels1Distinct100Rows() { probe(1,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Shared0List() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Shared0Loop() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Shared0Rows() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Shared4List() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Shared4Loop() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Shared4Rows() { probe(3,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Shared100List() { probe(3,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Shared100Loop() { probe(3,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Shared100Rows() { probe(3,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Distinct0List() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Distinct0Loop() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Distinct0Rows() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Distinct4List() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Distinct4Loop() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Distinct4Rows() { probe(3,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels3Distinct100List() { probe(3,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels3Distinct100Loop() { probe(3,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels3Distinct100Rows() { probe(3,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Shared0List() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Shared0Loop() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Shared0Rows() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Shared4List() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Shared4Loop() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Shared4Rows() { probe(20,true,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Shared100List() { probe(20,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Shared100Loop() { probe(20,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Shared100Rows() { probe(20,true,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Distinct0List() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Distinct0Loop() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Distinct0Rows() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Distinct4List() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Distinct4Loop() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Distinct4Rows() { probe(20,false,4,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
    @IsTest static void Labels20Distinct100List() { probe(20,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',true,false); }
    @IsTest static void Labels20Distinct100Loop() { probe(20,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,false); }
    @IsTest static void Labels20Distinct100Rows() { probe(20,false,100,'SELECT toLabel(Site__r.Mood__c) MLBL, Site__r.Name, Site__r.Detail__c FROM KnVisit__c',false,true); }
}
