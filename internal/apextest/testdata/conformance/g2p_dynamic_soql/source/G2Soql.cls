@IsTest private class G2SoqlVERSION {
    @IsTest static void m_baseline() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'baseline', observed}}));
    }
    @IsTest static void m_noLimit() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'noLimit', observed}}));
    }
    @IsTest static void m_limitTwo() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 2');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'limitTwo', observed}}));
    }
    @IsTest static void m_offsetOne() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 1 OFFSET 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'offsetOne', observed}}));
    }
    @IsTest static void m_withWhere() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account WHERE Name != null');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withWhere', observed}}));
    }
    @IsTest static void m_withOrder() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account ORDER BY Name');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withOrder', observed}}));
    }
    @IsTest static void m_withGroup() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account GROUP BY Name');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withGroup', observed}}));
    }
    @IsTest static void m_withAllRows() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account ALL ROWS');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withAllRows', observed}}));
    }
    @IsTest static void m_forUpdate() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 1 FOR UPDATE');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'forUpdate', observed}}));
    }
    @IsTest static void m_badFilter() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account WHERE G2BadFilter__c = null');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'badFilter', observed}}));
    }
    @IsTest static void m_badSort() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account ORDER BY G2BadSort__c');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'badSort', observed}}));
    }
    @IsTest static void m_badChild() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c, (SELECT Id FROM G2BadKids__r) FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'badChild', observed}}));
    }
    @IsTest static void m_withChild() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c, (SELECT Id FROM Contacts) FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withChild', observed}}));
    }
    @IsTest static void m_withTypeof() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c, TYPEOF Owner WHEN User THEN LastName ELSE Name END FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'withTypeof', observed}}));
    }
    @IsTest static void m_childFirst() {
        String observed;
        try {
            Database.query('SELECT (SELECT Id FROM Contacts), nsq__Key__c FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'childFirst', observed}}));
    }
    @IsTest static void m_typeFirst() {
        String observed;
        try {
            Database.query('SELECT TYPEOF Owner WHEN User THEN LastName ELSE Name END, nsq__Key__c FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'typeFirst', observed}}));
    }
    @IsTest static void m_rootAlias() {
        String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account a LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'rootAlias', observed}}));
    }
    @IsTest static void m_aliasQualified() {
        String observed;
        try {
            Database.query('SELECT a.nsq__Key__c FROM Account a LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'aliasQualified', observed}}));
    }
    @IsTest static void m_caseSpelling() {
        String observed;
        try {
            Database.query('sElEcT NsQ__kEy__C FrOm aCcOuNt LiMiT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'caseSpelling', observed}}));
    }
    @IsTest static void m_hasNamesake() {
        String observed;
        try {
            Database.query('SELECT nsq__G2Local__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'hasNamesake', observed}}));
    }
    @IsTest static void m_validGroup() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account GROUP BY Name');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validGroup', observed}}));
    }
    @IsTest static void m_validWhere() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account WHERE Name != null');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validWhere', observed}}));
    }
    @IsTest static void m_validOrder() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account ORDER BY Name');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validOrder', observed}}));
    }
    @IsTest static void m_validAllRows() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account ALL ROWS');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validAllRows', observed}}));
    }
    @IsTest static void m_validForUpdate() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account LIMIT 1 FOR UPDATE');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validForUpdate', observed}}));
    }
    @IsTest static void m_validChild() {
        String observed;
        try {
            Database.query('SELECT Name, (SELECT Id FROM Contacts) FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validChild', observed}}));
    }
    @IsTest static void m_typeControl() {
        String observed;
        try {
            Database.query('SELECT TYPEOF Owner WHEN User THEN LastName ELSE Name END FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'typeControl', observed}}));
    }
    @IsTest static void m_filterControl() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account WHERE G2BadFilter__c = null');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'filterControl', observed}}));
    }
    @IsTest static void m_sortControl() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account ORDER BY G2BadSort__c');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'sortControl', observed}}));
    }
    @IsTest static void m_childControl() {
        String observed;
        try {
            Database.query('SELECT Name, (SELECT Id FROM G2BadKids__r) FROM Account');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'childControl', observed}}));
    }
    @IsTest static void m_validAlias() {
        String observed;
        try {
            Database.query('SELECT a.Name FROM Account a LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validAlias', observed}}));
    }
    @IsTest static void m_validNamesake() {
        String observed;
        try {
            Database.query('SELECT G2Local__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validNamesake', observed}}));
    }
    @IsTest static void m_validDirect() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validDirect', observed}}));
    }
    @IsTest static void m_validOffset() {
        String observed;
        try {
            Database.query('SELECT Name FROM Account LIMIT 1 OFFSET 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'validOffset', observed}}));
    }
    @IsTest static void m_helper() {
        String observed;
        try {
            G2SoqlWorkerVERSION.probe('SELECT nsq__Key__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'helper', observed}}));
    }
    @IsTest static void m_helperControl() {
        String observed;
        try {
            G2SoqlWorkerVERSION.probe('SELECT Name FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'helperControl', observed}}));
    }
    @IsTest static void m_runAs() {
        String observed;
        System.runAs(new User(Id = UserInfo.getUserId())) {

        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'runAs', observed}}));
    }
    @IsTest static void m_runAsControl() {
        String observed;
        System.runAs(new User(Id = UserInfo.getUserId())) {

        try {
            Database.query('SELECT Name FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'runAsControl', observed}}));
    }
    @IsTest static void m_async() {
        String observed = 'ok';
        Test.startTest();
        System.enqueueJob(new G2SoqlWorkerVERSION('SELECT nsq__Key__c FROM Account LIMIT 1'));
        try {
            Test.stopTest();
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'async', observed}}));
    }
    @IsTest static void m_asyncControl() {
        String observed = 'ok';
        Test.startTest();
        System.enqueueJob(new G2SoqlWorkerVERSION('SELECT Name FROM Account LIMIT 1'));
        try {
            Test.stopTest();
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'asyncControl', observed}}));
    }
}
