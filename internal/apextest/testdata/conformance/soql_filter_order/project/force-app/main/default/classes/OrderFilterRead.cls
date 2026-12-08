@IsTest
public class OrderFilterRead {
    Id accountId;
    Id contactId;
    Set<Id> accountIds;
    Map<Id,String> labelById = new Map<Id,String>();
    void loadLabels(String objectName) {
        List<SObject> records = Database.query('SELECT Id, Description FROM ' + objectName);
        System.assertEquals(14, records.size(), objectName);
        for (SObject record : records) labelById.put(record.Id, (String)record.get('Description'));
    }
    String window;
    List<String> answers = new List<String>();
    void observe(String key, String selection, String children, String parentFrom) {
        String statement = selection + window;
        if (children != '') {
            statement = 'SELECT Id, (' + statement + ')' + parentFrom;
        }
        List<String> labels = new List<String>();
        try {
            Id parentAccount = accountId;
            Id parentContact = contactId;
            Set<Id> parents = accountIds;
            List<SObject> rows = Database.query(statement);
            if (children != '') {
                System.assertEquals(1, rows.size());
                rows = rows[0].getSObjects(children);
            }
            for (SObject row : rows) {
                labels.add(labelById.get(row.Id));
            }
            answers.add(key + '|' + String.join(labels, ','));
        } catch (QueryException err) {
            answers.add(key + '|' + err.getTypeName() + ': ' + err.getMessage());
        }
    }
    public static void capture(Integer groupNumber, String window) {
        OrderFilterRead probe = new OrderFilterRead();
        for (String objectName : new List<String>{'Account','Contact','Opportunity','Lead','Case'}) {
            probe.loadLabels(objectName);
        }
        probe.accountId = [SELECT Id FROM Account WHERE AccountNumber = 'r0'].Id;
        probe.accountIds = new Map<Id,Account>([SELECT Id FROM Account WHERE AccountNumber IN ('r0','r1')]).keySet();
        probe.contactId = [SELECT Id FROM Contact WHERE Department = 'r0'].Id;
        probe.window = window;
        if (groupNumber == 0) {
            probe.observe('account_and', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\' AND Industry = \'x\'', '', '');
            probe.observe('account_or', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\' OR Industry = \'x\'', '', '');
            probe.observe('account_in', 'SELECT Id, Name FROM Account WHERE Name IN (\'A mid Twin\',\'A mid Cove\',\'B mid Elm\',\'A Fern\')', '', '');
            probe.observe('account_equal', 'SELECT Id, Name FROM Account WHERE Name = \'A mid Twin\'', '', '');
            probe.observe('account_gt', 'SELECT Id, Name FROM Account WHERE Name > \'A mid Glen\'', '', '');
        }
        if (groupNumber == 1) {
            probe.observe('account_contains', 'SELECT Id, Name FROM Account WHERE Name LIKE \'%mid%\'', '', '');
            probe.observe('account_created', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\' AND CreatedDate >= 2000-01-01T00:00:00Z', '', '');
            probe.observe('contact_compound', 'SELECT Id, LastName FROM Contact WHERE LastName LIKE \'A%\' AND FirstName LIKE \'F%\'', '', '');
            probe.observe('contact_accounts', 'SELECT Id, LastName FROM Contact WHERE AccountId IN :parents', '', '');
            probe.observe('opportunity_name', 'SELECT Id, Name FROM Opportunity WHERE Name LIKE \'A%\'', '', '');
        }
        if (groupNumber == 2) {
            probe.observe('lead_last', 'SELECT Id, LastName FROM Lead WHERE LastName LIKE \'A%\'', '', '');
            probe.observe('lead_name', 'SELECT Id, LastName FROM Lead WHERE Name LIKE \'F%\'', '', '');
            probe.observe('case_subject', 'SELECT Id, Subject FROM Case WHERE Subject LIKE \'A%\'', '', '');
            probe.observe('opps_name', 'SELECT Id, Name FROM Opportunities WHERE Name LIKE \'A%\'', 'Opportunities', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('opps_compound', 'SELECT Id, Name FROM Opportunities WHERE Name LIKE \'A%\' AND StageName = \'Prospecting\'', 'Opportunities', ' FROM Account WHERE Id = :parentAccount');
        }
        if (groupNumber == 3) {
            probe.observe('cases_subject', 'SELECT Id, Subject FROM Cases WHERE Subject LIKE \'A%\'', 'Cases', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('cases_compound', 'SELECT Id, Subject FROM Cases WHERE Subject LIKE \'A%\' AND Origin = \'Phone\'', 'Cases', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contacts_first', 'SELECT Id, LastName FROM Contacts WHERE FirstName LIKE \'F%\'', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contacts_name', 'SELECT Id, LastName FROM Contacts WHERE Name LIKE \'F%\'', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contacts_compound', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'A%\' AND FirstName LIKE \'F%\'', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
        }
        if (groupNumber == 4) {
            probe.observe('contact_cases', 'SELECT Id, Subject FROM Cases WHERE Subject LIKE \'A%\'', 'Cases', ' FROM Contact WHERE Id = :parentContact');
            probe.observe('contact_cases_compound', 'SELECT Id, Subject FROM Cases WHERE Subject LIKE \'A%\' AND Origin = \'Phone\'', 'Cases', ' FROM Contact WHERE Id = :parentContact');
            probe.observe('control_account_prefix', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\'', '', '');
            probe.observe('control_contacts_last', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'A%\'', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('control_empty', 'SELECT Id, Name FROM Account WHERE Name LIKE \'NothingMatches%\'', '', '');
        }
        if (groupNumber == 5) {
            probe.observe('reject_case_name', 'SELECT Id, Subject FROM Case WHERE Name LIKE \'A%\'', '', '');
            probe.observe('id_account', 'SELECT Id, Name FROM Account ORDER BY Id', '', '');
            probe.observe('id_contact', 'SELECT Id, LastName FROM Contact ORDER BY Id', '', '');
            probe.observe('id_opportunity', 'SELECT Id, Name FROM Opportunity ORDER BY Id', '', '');
            probe.observe('id_lead', 'SELECT Id, LastName FROM Lead ORDER BY Id', '', '');
        }
        if (groupNumber == 6) {
            probe.observe('id_case', 'SELECT Id, Subject FROM Case ORDER BY Id', '', '');
            probe.observe('id_account_opportunities', 'SELECT Id, Name FROM Opportunities ORDER BY Id', 'Opportunities', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('id_account_contacts', 'SELECT Id, LastName FROM Contacts ORDER BY Id', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('id_account_cases', 'SELECT Id, Subject FROM Cases ORDER BY Id', 'Cases', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('id_contact_cases', 'SELECT Id, Subject FROM Cases ORDER BY Id', 'Cases', ' FROM Contact WHERE Id = :parentContact');
        }
        if (groupNumber == 7) {
            probe.observe('opps_all', 'SELECT Id, Name FROM Opportunities', 'Opportunities', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contacts_all', 'SELECT Id, LastName FROM Contacts', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('cases_all', 'SELECT Id, Subject FROM Cases', 'Cases', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contact_cases_all', 'SELECT Id, Subject FROM Cases', 'Cases', ' FROM Contact WHERE Id = :parentContact');
            probe.observe('lead_first', 'SELECT Id, FirstName FROM Lead WHERE FirstName LIKE \'F%\'', '', '');
        }
        if (groupNumber == 8) {
            probe.observe('account_prefix_by_id', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\' ORDER BY Id', '', '');
            probe.observe('account_prefix_by_name', 'SELECT Id, Name FROM Account WHERE Name LIKE \'A%\' ORDER BY Name, Id', '', '');
            probe.observe('contacts_last_by_id', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'A%\' ORDER BY Id', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
            probe.observe('contacts_last_by_name', 'SELECT Id, LastName FROM Contacts WHERE LastName LIKE \'A%\' ORDER BY LastName DESC, Id', 'Contacts', ' FROM Account WHERE Id = :parentAccount');
        }
        System.assert(false, 'ORDER_ROWS|' + JSON.serialize(probe.answers));
    }
}
