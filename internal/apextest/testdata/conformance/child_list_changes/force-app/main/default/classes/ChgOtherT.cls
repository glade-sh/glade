@IsTest
private class ChgOtherT {
    @IsTest
    static void inACalledMethod() {
        String r = '';
        try {
            Account a = Chg.queried();
            ChgOther.change(a);
            r = Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void ofAListInACalledMethod() {
        String r = '';
        try {
            Account a = Chg.queried();
            ChgOther.changeRows(a.Contacts);
            r = Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void thenJson() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts[0] = Chg.x();
            a.Contacts[1].LastName = 'y';
            r = ChgOther.inJson(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void thenUpdate() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts[0].LastName = 'x';
            update a.Contacts;
            r = Chg.told(a) + ' stored ' + ChgOther.stored(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void thenUpdateOfWritten() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts[0] = new Contact(Id = a.Contacts[0].Id, LastName = 'x');
            update a.Contacts;
            r = Chg.told(a) + ' stored ' + ChgOther.stored(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void thenDelete() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts.remove(0);
            delete a.Contacts;
            r = Chg.told(a) + ' stored ' + ChgOther.stored(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void heldThenUpdate() {
        String r = '';
        try {
            Account a = Chg.queried();
            List<Contact> held = a.Contacts;
            held[0].LastName = 'x';
            held.remove(1);
            update held;
            r = Chg.told(a) + ' stored ' + ChgOther.stored(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void thenClone() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts[0] = Chg.x();
            a.Contacts[1].LastName = 'y';
            r = Chg.told(a.clone(true, true, true, true)) + Chg.told(a.clone(true, false));
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void cloneSharesRows() {
        String r = '';
        try {
            Account a = Chg.queried();
            Account b = a.clone(true, false);
            Account d = a.clone(true, true, true, true);
            a.Contacts[0].LastName = 'x';
            r = Chg.told(a) + Chg.told(b) + Chg.told(d);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void twoHolders() {
        String r = '';
        try {
            Account a = Chg.queried();
            Account b = a;
            b.Contacts[0].LastName = 'x';
            b.Contacts.remove(1);
            r = Chg.told(a) + Chg.told(b);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void twoVariables() {
        String r = '';
        try {
            Account a = Chg.queried();
            List<Contact> one = a.Contacts;
            List<Contact> two = a.Contacts;
            one.remove(0);
            one[0].LastName = 'y';
            r = Chg.names(one) + ' ' + Chg.names(two) + Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void putSObject() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.put('Contacts', new List<Contact>{ Chg.x() });
            r = Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void whileRemoving() {
        String r = '';
        try {
            Account a = Chg.queried();
            Integer n = 0;
            while (!a.Contacts.isEmpty() && n < 5) {
                a.Contacts.remove(0);
                n++;
            }
            r = n + Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void forEachRemoving() {
        String r = '';
        try {
            Account a = Chg.queried();
            Integer n = 0;
            for (Contact c : a.Contacts) {
                a.Contacts.remove(0);
                n++;
            }
            r = n + Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void countUp() {
        String r = '';
        try {
            Account a = Chg.queried();
            for (Integer i = 0; i < a.Contacts.size(); i++) {
                a.Contacts[i] = new Contact(LastName = '' + i);
            }
            r = Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void notQueriedReadTwice() {
        String r = '';
        try {
            Account a = Chg.notQueried();
            r = Chg.names(a.Contacts) + ' ' + Chg.names(a.Contacts) + ' ' + a.Contacts.size();
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void notQueriedGetSObjects() {
        String r = '';
        try {
            Account a = Chg.notQueried();
            r = Chg.names(a.getSObjects('Contacts'));
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void notQueriedJson() {
        String r = '';
        try {
            Account a = Chg.notQueried();
            a.Contacts.add(Chg.x());
            r = '' + JSON.serialize(a).contains('Contacts');
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void emptyJson() {
        String r = '';
        try {
            Account a = Chg.empty();
            a.Contacts.add(Chg.x());
            r = '' + JSON.serialize(a).contains('Contacts');
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void parentOfRow() {
        String r = '';
        try {
            Account a = Chg.queried();
            r = '' + (a.Contacts[0].Account == null);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
    @IsTest
    static void inASet() {
        String r = '';
        try {
            Account a = Chg.queried();
            a.Contacts[0].LastName = 'x';
            Set<Contact> s = new Set<Contact>(a.Contacts);
            r = '' + s.contains(a.Contacts[0]) + Chg.told(a);
        } catch (Exception e) {
            r += Chg.said(e);
        }
        System.assert(false, 'ROWS\nresult: ' + r);
    }
}
