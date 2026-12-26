public class ParSeen {
    public static Boolean active = false;
    public static String act = 'none';
    public static SObject given;
    public static SObject kept;
    public static List<String> rows = new List<String>();
    public static void fire(System.TriggerOperation op, List<SObject> newOnes, List<SObject> oldOnes, Map<Id, SObject> newMap, Map<Id, SObject> oldMap) {
        if (!active) {
            return;
        }
        String place = String.valueOf(op).toLowerCase().replace('_', ' ');
        if (act != 'none') {
            acts(place, newOnes);
            return;
        }
        if (newOnes != null) {
            rows.add(place + ' new: ' + ParRead.all(newOnes[0]));
        }
        if (oldOnes != null) {
            rows.add(place + ' old: ' + ParRead.all(oldOnes[0]));
        }
        if (newMap != null) {
            rows.add(place + ' newMap: ' + ParRead.all(newMap.values()[0]));
        }
        if (oldMap != null) {
            rows.add(place + ' oldMap: ' + ParRead.all(oldMap.values()[0]));
        }
    }
    static void acts(String place, List<SObject> newOnes) {
        if (newOnes == null) {
            return;
        }
        String thrown = '';
        try {
            if (place.startsWith('before') && newOnes[0] instanceof Account) {
                Account a = (Account) newOnes[0];
                if (act == 'assign parent') {
                    a.Parent = (Account) given;
                } else if (act == 'assign Id') {
                    a.ParentId = given.Id;
                } else if (act == 'assign both') {
                    a.ParentId = given.Id;
                    a.Parent = (Account) given;
                } else if (act == 'decide') {
                    if (a.Parent.Name == null) {
                        a.Site = 'none';
                    } else {
                        a.Site = 'found ' + a.Parent.Name;
                    }
                }
            } else if (place.startsWith('before') && newOnes[0] instanceof Contact && act == 'decide') {
                Contact c = (Contact) newOnes[0];
                c.Title = c.Account.Name == null ? 'none' : 'found ' + c.Account.Name;
            } else if (place.startsWith('before') && newOnes[0] instanceof Child__c && act == 'decide') {
                Child__c c = (Child__c) newOnes[0];
                c.Text__c = c.Up__r.Name == null ? 'none' : 'found ' + c.Up__r.Name;
            }
            if (act == 'keep' && place.startsWith('after')) {
                kept = newOnes[0];
            }
            if (act == 'job' && place.startsWith('after')) {
                System.enqueueJob(new ParJob(newOnes));
            }
        } catch (Exception e) {
            thrown = ' ' + e.getTypeName() + ' ' + e.getMessage();
        }
        rows.add(place + ': ' + ParRead.all(newOnes[0]) + thrown);
    }
}
