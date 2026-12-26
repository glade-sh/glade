@IsTest
private class RingItemT {
    @IsTest
    static void itemsByRecord() {
        Ring.items();
        Ring.i1.Up__r = Ring.i2;
        Ring.i2.Up__r = Ring.i1;
        String r = 'done';
        try {
            update new List<RingItem__c>{ Ring.i1, Ring.i2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemsByRecordOne() {
        Ring.items();
        Ring.i1.Up__r = Ring.i2;
        Ring.i2.Up__r = Ring.i1;
        String r = 'done';
        try {
            update Ring.i1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemsByKey() {
        Ring.items();
        Ring.i1.Up__r = new RingItem__c(Key__c = 'k2');
        Ring.i2.Up__r = new RingItem__c(Key__c = 'k1');
        String r = 'done';
        try {
            update new List<RingItem__c>{ Ring.i1, Ring.i2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemByKey() {
        Ring.items();
        Ring.i1.Up__r = new RingItem__c(Key__c = 'k2');
        String r = 'done';
        try {
            update Ring.i1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemItselfByKey() {
        Ring.items();
        Ring.i1.Up__r = new RingItem__c(Key__c = 'k1');
        String r = 'done';
        try {
            update Ring.i1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemItselfByRecord() {
        Ring.items();
        Ring.i1.Up__r = Ring.i1;
        String r = 'done';
        try {
            update Ring.i1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemsById() {
        Ring.items();
        Ring.i1.Up__c = Ring.i2.Id;
        Ring.i2.Up__c = Ring.i1.Id;
        String r = 'done';
        try {
            update new List<RingItem__c>{ Ring.i1, Ring.i2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemItselfById() {
        Ring.items();
        Ring.i1.Up__c = Ring.i1.Id;
        String r = 'done';
        try {
            update Ring.i1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemsNewByRecord() {
        Ring.items();
        RingItem__c n1 = new RingItem__c(Name = 'new1', Key__c = 'n1');
        RingItem__c n2 = new RingItem__c(Name = 'new2', Key__c = 'n2');
        n1.Up__r = n2;
        n2.Up__r = n1;
        String r = 'done';
        try {
            insert new List<RingItem__c>{ n1, n2 };
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemNewItselfByKey() {
        Ring.items();
        RingItem__c n1 = new RingItem__c(Name = 'new1', Key__c = 'n1', Up__r = new RingItem__c(Key__c = 'n1'));
        String r = 'done';
        try {
            insert n1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemsUpsertByKey() {
        Ring.items();
        Ring.i1.Up__r = Ring.i2;
        Ring.i2.Up__r = Ring.i1;
        String r = 'done';
        try {
            upsert new List<RingItem__c>{ Ring.i1, Ring.i2 } Key__c;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
    @IsTest
    static void itemNewWithStoredRecord() {
        Ring.items();
        RingItem__c n1 = new RingItem__c(Name = 'new1', Key__c = 'n1');
        n1.Up__r = Ring.i1;
        String r = 'done';
        try {
            insert n1;
        } catch (Exception e) {
            r = Ring.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r + '\nstored: ' + Ring.itemsStored() + '\nin memory: ' + (Ring.i1.Up__r == null ? 'null' : Ring.i1.Up__r.Name) + ' ' + (Ring.i1.Up__c != null));
    }
}
