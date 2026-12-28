@IsTest
private class HeapObjectLife {
    private class ProbeException extends Exception {}
    private class Mock implements HttpCalloutMock {
        public HttpResponse respond(HttpRequest req) { return new HttpResponse(); }
    }

    @IsTest static void emptyCaseXXXX() {

        Integer before = Limits.getHeapSize();

        Integer h1 = Limits.getHeapSize();

        Integer h2 = Limits.getHeapSize();

        Integer h3 = Limits.getHeapSize();

        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void optionsXXXXXX() {

        Integer before = Limits.getHeapSize();
        Database.DMLOptions x = new Database.DMLOptions();
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = new Database.DMLOptions();
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void insert1XXXXXX() {

        Integer before = Limits.getHeapSize();
        List<Database.SaveResult> x = Database.insert(new List<Account>{new Account(Name='a')}, false);
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Database.insert(new List<Account>{new Account(Name='a')}, false);
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void insert3XXXXXX() {

        Integer before = Limits.getHeapSize();
        List<Database.SaveResult> x = Database.insert(new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}, false);
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Database.insert(new List<Account>{new Account(Name='a'), new Account(Name='b'), new Account(Name='c')}, false);
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void savepointOnly() {

        Integer before = Limits.getHeapSize();
        Savepoint x = Database.setSavepoint();
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Database.setSavepoint();
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void rollbackTwice() {

        Integer before = Limits.getHeapSize();
        Savepoint sp = Database.setSavepoint();
        Integer h1 = Limits.getHeapSize();
        Database.rollback(sp); sp = null;
        Integer h2 = Limits.getHeapSize();
        sp = Database.setSavepoint();
        Integer h3 = Limits.getHeapSize();
        Database.rollback(sp); sp = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void rollbackHeldX() {

        Integer before = Limits.getHeapSize();
        Savepoint sp = Database.setSavepoint();
        Integer h1 = Limits.getHeapSize();
        Database.rollback(sp);
        Integer h2 = Limits.getHeapSize();
        Savepoint sq = Database.setSavepoint();
        Integer h3 = Limits.getHeapSize();
        Database.rollback(sq);
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void levelXXXXXXXX() {

        Integer before = Limits.getHeapSize();
        LoggingLevel x = LoggingLevel.INFO;
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = LoggingLevel.INFO;
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void create5XXXXXX() {

        Integer before = Limits.getHeapSize();
        ProbeException x = new ProbeException('xxxxx');
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = new ProbeException('xxxxx');
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void throw5XXXXXXX() {

        Integer before = Limits.getHeapSize();
        Exception x; try { throw new ProbeException('xxxxx'); } catch (ProbeException ex) { x = ex; }
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        try { throw new ProbeException('xxxxx'); } catch (ProbeException ex) { x = ex; }
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void create50XXXXX() {

        Integer before = Limits.getHeapSize();
        ProbeException x = new ProbeException('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx');
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = new ProbeException('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx');
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void throw50XXXXXX() {

        Integer before = Limits.getHeapSize();
        Exception x; try { throw new ProbeException('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx'); } catch (ProbeException ex) { x = ex; }
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        try { throw new ProbeException('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx'); } catch (ProbeException ex) { x = ex; }
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void divideXXXXXXX() {

        Integer before = Limits.getHeapSize();
        Exception x; try { Integer q = 1 / 0; } catch (Exception ex) { x = ex; }
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        try { Integer q = 1 / 0; } catch (Exception ex) { x = ex; }
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void generatorXXXX() {

        Integer before = Limits.getHeapSize();
        JSONGenerator x = JSON.createGenerator(false);
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = JSON.createGenerator(false);
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void parser10XXXXX() {

        Integer before = Limits.getHeapSize();
        JSONParser x = JSON.createParser('"xxxxxxxx"');
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = JSON.createParser('"xxxxxxxx"');
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void parser200XXXX() {

        Integer before = Limits.getHeapSize();
        JSONParser x = JSON.createParser('"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"');
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = JSON.createParser('"xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx"');
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void geoPointXXXXX() {

        Integer before = Limits.getHeapSize();
        System.Location x = Location.newInstance(1, 2);
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Location.newInstance(1, 2);
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void emailXXXXXXXX() {

        Integer before = Limits.getHeapSize();
        Messaging.SingleEmailMessage x = new Messaging.SingleEmailMessage();
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = new Messaging.SingleEmailMessage();
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void accessXXXXXXX() {

        Integer before = Limits.getHeapSize();
        AccessType x = AccessType.READABLE;
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = AccessType.READABLE;
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void typeAccountXX() {

        Integer before = Limits.getHeapSize();
        Type x = Account.class;
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Account.class;
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void typeContactXX() {

        Integer before = Limits.getHeapSize();
        Type x = Contact.class;
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = Contact.class;
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void mockOnlyXXXXX() {

        Integer before = Limits.getHeapSize();
        Mock x = new Mock();
        Integer h1 = Limits.getHeapSize();
        x = null;
        Integer h2 = Limits.getHeapSize();
        x = new Mock();
        Integer h3 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + after);




    }

    @IsTest static void mockSetXXXXXX() {

        Integer before = Limits.getHeapSize();
        Mock x = new Mock();
        Integer h1 = Limits.getHeapSize();
        Test.setMock(HttpCalloutMock.class, x);
        Integer h2 = Limits.getHeapSize();
        x = null;
        Integer h3 = Limits.getHeapSize();
        x = new Mock();
        Integer h4 = Limits.getHeapSize();
        Test.setMock(HttpCalloutMock.class, x);
        Integer h5 = Limits.getHeapSize();
        x = null;
        Integer after = Limits.getHeapSize();
        System.assert(false, 'H|' + before + '|' + h1 + '|' + h2 + '|' + h3 + '|' + h4 + '|' + h5 + '|' + after);
    }

    @IsTest static void passCheckXXXX() {
        Integer before = Limits.getHeapSize();
        Integer after = Limits.getHeapSize();
        System.assert(before > 0 && after > 0);












    }
}
