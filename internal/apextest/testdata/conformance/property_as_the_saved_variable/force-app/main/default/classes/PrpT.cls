@IsTest
private class PrpT {
    @IsTest
    static void staticOne() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                insert Prp.one;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Database.insert(Prp.one);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                update Prp.one;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                upsert Prp.one;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                upsert Prp.one;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                delete Prp.one;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticMany() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                insert Prp.many;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Database.insert(Prp.many);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                update Prp.many;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                upsert Prp.many;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                upsert Prp.many;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                delete Prp.many;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void variableOne() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                insert p.ownOne;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                Database.insert(p.ownOne);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                update p.ownOne;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                upsert p.ownOne;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                upsert p.ownOne;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                delete p.ownOne;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void variableMany() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                insert p.ownMany;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                Database.insert(p.ownMany);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                update p.ownMany;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp p = new Prp();
                upsert p.ownMany;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                upsert p.ownMany;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp p = new Prp();
                delete p.ownMany;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void insideOne() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.one0();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.one1();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.one2();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.one3();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.one4();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.one5();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void insideMany() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.many0();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.many1();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.many2();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                Prp.many3();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.many4();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                Prp.many5();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void insideOwnOne() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownOne0();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownOne1();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownOne2();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownOne3();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownOne4();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownOne5();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void insideOwnMany() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownMany0();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownMany1();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownMany2();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().ownMany3();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownMany4();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().ownMany5();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(true);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
    @IsTest
    static void insideBareOne() {
        String rows = 'ROWS';
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().bareOne0();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ninsert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().bareOne1();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nDatabase.insert: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().bareOne2();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupdate: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('new');
            String r = 'done';
            try {
                new Prp().bareOne3();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a new one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().bareOne4();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nupsert of a stored one: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        {
            Prp.start('stored');
            String r = 'done';
            try {
                new Prp().bareOne5();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\ndelete: ' + r + ' ' + Prp.state(false);
            delete [SELECT Id FROM Account];
        }
        System.assert(false, rows);
    }
}
