public class Nq {
    public static Boolean watched = false;
    public static String seen = '';
    public static Account stored() {
        Account p = new Account(Name = 'p');
        insert p;
        children(p.Id);
        return p;
    }
    public static void children(Id p) {
        insert new List<Contact>{ new Contact(LastName = 'a', AccountId = p), new Contact(LastName = 'b', AccountId = p) };
    }
    public static NqTop__c storedTop() {
        NqTop__c p = new NqTop__c(Name = 'p');
        insert p;
        kids(p.Id);
        return p;
    }
    public static void kids(Id p) {
        insert new List<NqKid__c>{ new NqKid__c(Name = 'a', Up__c = p), new NqKid__c(Name = 'b', Up__c = p) };
    }
    public static String reads(String at, Account a) {
        String all = '';
        {
            String r = '';
            try {
                r = '' + a.Contacts.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' size: ' + r;
        }
        {
            String r = '';
            try {
                Integer n = 0;
                for (Contact c : a.Contacts) {
                    n++;
                }
                r = '' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' for each: ' + r;
        }
        {
            String r = '';
            try {
                r = '' + (a.Contacts == null);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' is null: ' + r;
        }
        {
            String r = '';
            try {
                r = '' + (a.Contacts[0].Id == null);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' first row: ' + r;
        }
        {
            String r = '';
            try {
                List<Contact> rows = a.Contacts;
                r = '' + rows.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' assigned: ' + r;
        }
        {
            String r = '';
            try {
                List<SObject> rows = a.getSObjects('Contacts');
                r = rows == null ? 'null' : '' + rows.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' getSObjects: ' + r;
        }
        return all;
    }
    public static String reads(String at, NqTop__c a) {
        String all = '';
        {
            String r = '';
            try {
                r = '' + a.Kids__r.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' size: ' + r;
        }
        {
            String r = '';
            try {
                Integer n = 0;
                for (NqKid__c c : a.Kids__r) {
                    n++;
                }
                r = '' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' for each: ' + r;
        }
        {
            String r = '';
            try {
                r = '' + (a.Kids__r == null);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' is null: ' + r;
        }
        {
            String r = '';
            try {
                r = '' + (a.Kids__r[0].Id == null);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' first row: ' + r;
        }
        {
            String r = '';
            try {
                List<NqKid__c> rows = a.Kids__r;
                r = '' + rows.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' assigned: ' + r;
        }
        {
            String r = '';
            try {
                List<SObject> rows = a.getSObjects('Kids__r');
                r = rows == null ? 'null' : '' + rows.size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            all += '\n' + at + ' getSObjects: ' + r;
        }
        return all;
    }
}
