@IsTest
private class V060ProbeTest {
    private static void emit(String value) { System.assert(false, 'V060OBS|' + value); }

    @IsTest static void triggerAccount() {
        Account observed = new Account(Name='V060-account');
        Account control = new Account(Name='V060-control', Description='untouched');
        insert new List<Account>{observed,control};
        emit([SELECT Description FROM Account WHERE Id=:observed.Id].Description + '|' + [SELECT Description FROM Account WHERE Id=:control.Id].Description);
    }
    @IsTest static void triggerContact() {
        Contact direct = new Contact(LastName='V060-contact');
        Contact nested = new Contact(LastName='V060-nested');
        Contact control = new Contact(LastName='V060-control',Description='untouched');
        insert new List<Contact>{direct,nested,control};
        emit([SELECT Description FROM Contact WHERE Id=:direct.Id].Description + '|' + [SELECT Description FROM Contact WHERE Id=:nested.Id].Description + '|' + [SELECT Description FROM Contact WHERE Id=:control.Id].Description);
    }
    @IsTest static void triggerDate() {
        Account a = new Account(Name='V060-date-trigger');
        insert a;
        emit([SELECT Description FROM Account WHERE Id=:a.Id].Description);
    }
    @IsTest static void queueableDate() {
        Test.startTest();
        System.enqueueJob(new V060DateJob());
        Test.stopTest();
        emit([SELECT Description FROM Account WHERE Name='V060-date-async'].Description);
    }
    @IsTest static void decimalArray() {
        Decimal[] amounts = new Decimal[]{2};
        Decimal old = amounts[0]++;
        emit('old=' + old + '|new=' + amounts[0]);
    }
    @IsTest static void decimalInitializer() {
        Decimal[] amounts = new Decimal[]{2};
        Decimal[] initial = new Decimal[]{amounts[0]++};
        emit('old=' + initial[0] + '|new=' + amounts[0]);
    }
    private static Decimal take(Decimal[] amounts) { return amounts[0]++; }
    @IsTest static void decimalReturn() {
        Decimal[] amounts = new Decimal[]{2};
        Decimal old = take(amounts);
        emit('old=' + old + '|new=' + amounts[0]);
    }
    @IsTest static void decimalControl() {
        Decimal[] amounts = new Decimal[]{2};
        Decimal old = amounts[0];
        amounts[0]++;
        emit('old=' + old + '|new=' + amounts[0]);
    }
    private class Reply implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest req) {
            HttpResponse response = new HttpResponse();
            response.setStatusCode(202);
            return response;
        }
    }
    @IsTest static void siblingSend() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        V060Rollback.perform();
        emit(V060Send.observe());
    }
    @IsTest static void mixedSend() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        V060Rollback.perform();
        emit(V060Send60.observe());
    }
    @IsTest static void mixedRollback() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        V060Rollback60.perform();
        emit(V060Send.observe());
    }
    @IsTest static void sendControl() {
        Test.setMock(HttpCalloutMock.class, new Reply());
        emit(V060Send.observe());
    }
    @IsTest static void describe() {
        String app, emptyModule, namedModule;
        try { Schema.getAppDescribe('Sales'); app='ok'; } catch(Exception e) { app=e.getTypeName(); }
        try { Schema.getModuleDescribe(); emptyModule='ok'; } catch(Exception e) { emptyModule=e.getTypeName(); }
        try { Schema.getModuleDescribe('Sales'); namedModule='ok'; } catch(Exception e) { namedModule=e.getTypeName(); }
        emit(app+'|'+emptyModule+'|'+namedModule+'|'+Schema.getGlobalDescribe().containsKey('Account'));
    }
}
