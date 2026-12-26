// Reads a parent through a record: its Name, its Id, the parent itself, and getSObject.
public class ParRead {
    public static final Map<String, List<String>> PATHS = new Map<String, List<String>>{ 'Account' => new List<String>{ 'Parent', 'Owner', 'CreatedBy' }, 'Contact' => new List<String>{ 'Account', 'ReportsTo', 'Owner', 'CreatedBy' }, 'Case' => new List<String>{ 'Account', 'Contact', 'Owner' }, 'Opportunity' => new List<String>{ 'Account', 'Owner' }, 'Child__c' => new List<String>{ 'Up__r', 'Master__r', 'RecordType', 'CreatedBy' } };
    static String text(String name) {
        return name == null ? 'null' : name == UserInfo.getName() ? 'me' : name;
    }
    static String typed(String path, SObject record) {
        if (path == 'Account.Parent') {
            Account x = (Account) record;
            return text(x.Parent.Name) + ' ' + (x.Parent.Id == null ? 'null' : 'Id') + ' ' + (x.Parent == null ? 'null' : 'record');
        }
        if (path == 'Account.Owner') {
            Account x = (Account) record;
            return text(x.Owner.Name) + ' ' + (x.Owner.Id == null ? 'null' : 'Id') + ' ' + (x.Owner == null ? 'null' : 'record');
        }
        if (path == 'Account.CreatedBy') {
            Account x = (Account) record;
            return text(x.CreatedBy.Name) + ' ' + (x.CreatedBy.Id == null ? 'null' : 'Id') + ' ' + (x.CreatedBy == null ? 'null' : 'record');
        }
        if (path == 'Contact.Account') {
            Contact x = (Contact) record;
            return text(x.Account.Name) + ' ' + (x.Account.Id == null ? 'null' : 'Id') + ' ' + (x.Account == null ? 'null' : 'record');
        }
        if (path == 'Contact.ReportsTo') {
            Contact x = (Contact) record;
            return text(x.ReportsTo.Name) + ' ' + (x.ReportsTo.Id == null ? 'null' : 'Id') + ' ' + (x.ReportsTo == null ? 'null' : 'record');
        }
        if (path == 'Contact.Owner') {
            Contact x = (Contact) record;
            return text(x.Owner.Name) + ' ' + (x.Owner.Id == null ? 'null' : 'Id') + ' ' + (x.Owner == null ? 'null' : 'record');
        }
        if (path == 'Contact.CreatedBy') {
            Contact x = (Contact) record;
            return text(x.CreatedBy.Name) + ' ' + (x.CreatedBy.Id == null ? 'null' : 'Id') + ' ' + (x.CreatedBy == null ? 'null' : 'record');
        }
        if (path == 'Case.Account') {
            Case x = (Case) record;
            return text(x.Account.Name) + ' ' + (x.Account.Id == null ? 'null' : 'Id') + ' ' + (x.Account == null ? 'null' : 'record');
        }
        if (path == 'Case.Contact') {
            Case x = (Case) record;
            return text(x.Contact.Name) + ' ' + (x.Contact.Id == null ? 'null' : 'Id') + ' ' + (x.Contact == null ? 'null' : 'record');
        }
        if (path == 'Case.Owner') {
            Case x = (Case) record;
            return text(x.Owner.Name) + ' ' + (x.Owner.Id == null ? 'null' : 'Id') + ' ' + (x.Owner == null ? 'null' : 'record');
        }
        if (path == 'Opportunity.Account') {
            Opportunity x = (Opportunity) record;
            return text(x.Account.Name) + ' ' + (x.Account.Id == null ? 'null' : 'Id') + ' ' + (x.Account == null ? 'null' : 'record');
        }
        if (path == 'Opportunity.Owner') {
            Opportunity x = (Opportunity) record;
            return text(x.Owner.Name) + ' ' + (x.Owner.Id == null ? 'null' : 'Id') + ' ' + (x.Owner == null ? 'null' : 'record');
        }
        if (path == 'Child__c.Up__r') {
            Child__c x = (Child__c) record;
            return text(x.Up__r.Name) + ' ' + (x.Up__r.Id == null ? 'null' : 'Id') + ' ' + (x.Up__r == null ? 'null' : 'record');
        }
        if (path == 'Child__c.Master__r') {
            Child__c x = (Child__c) record;
            return text(x.Master__r.Name) + ' ' + (x.Master__r.Id == null ? 'null' : 'Id') + ' ' + (x.Master__r == null ? 'null' : 'record');
        }
        if (path == 'Child__c.RecordType') {
            Child__c x = (Child__c) record;
            return text(x.RecordType.Name) + ' ' + (x.RecordType.Id == null ? 'null' : 'Id') + ' ' + (x.RecordType == null ? 'null' : 'record');
        }
        if (path == 'Child__c.CreatedBy') {
            Child__c x = (Child__c) record;
            return text(x.CreatedBy.Name) + ' ' + (x.CreatedBy.Id == null ? 'null' : 'Id') + ' ' + (x.CreatedBy == null ? 'null' : 'record');
        }
        return 'no such path';
    }
    public static String one(SObject record, String relation) {
        String r;
        try {
            r = typed(String.valueOf(record.getSObjectType()) + '.' + relation, record);
        } catch (Exception e) {
            r = e.getTypeName() + ' ' + e.getMessage();
        }
        try {
            r += ' ' + (record.getSObject(relation) == null ? 'null' : 'record');
        } catch (Exception e) {
            r += ' ' + e.getTypeName();
        }
        return relation + ' ' + r;
    }
    public static String all(SObject record) {
        List<String> r = new List<String>();
        for (String relation : PATHS.get(String.valueOf(record.getSObjectType()))) {
            r.add(one(record, relation));
        }
        if (record instanceof Child__c) {
            Child__c c = (Child__c) record;
            try {
                r.add('formulas ' + c.UpName__c + ' ' + c.MasterName__c);
            } catch (Exception e) {
                r.add('formulas ' + e.getTypeName());
            }
        }
        return String.join(r, ', ');
    }
}
