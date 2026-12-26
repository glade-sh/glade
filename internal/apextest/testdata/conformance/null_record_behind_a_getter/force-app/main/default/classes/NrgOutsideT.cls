@IsTest
private class NrgOutsideT {
    @IsTest
    static void staticGetterId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.none.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.none.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.none.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.none.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.none.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.none.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.none.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.none.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.none.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.none.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.none.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.none.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.none.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.none.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.none.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.none.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.none.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.none.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.none.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.none.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.none.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.none.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.none.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.none.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.none.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.none.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.none.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.none.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.none.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.none.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.none.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :Nrg.none.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:Nrg.none.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = Nrg.none.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :Nrg.none.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :Nrg.none.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticAutoId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.autoNone.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.autoNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.autoNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.autoNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.autoNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.autoNone.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.autoNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticAutoName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.autoNone.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.autoNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.autoNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.autoNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.autoNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.autoNone.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.autoNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticAutoParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.autoNone.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.autoNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.autoNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.autoNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.autoNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.autoNone.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.autoNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticAutoParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.autoNone.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.autoNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.autoNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.autoNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.autoNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.autoNone.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.autoNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticAutoNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.autoNone.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.autoNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.autoNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :Nrg.autoNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:Nrg.autoNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = Nrg.autoNone.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :Nrg.autoNone.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :Nrg.autoNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldNone.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.fieldNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.fieldNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.fieldNone.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.fieldNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldNone.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.fieldNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.fieldNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.fieldNone.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.fieldNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldNone.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.fieldNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.fieldNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.fieldNone.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.fieldNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldNone.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.fieldNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.fieldNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.fieldNone.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.fieldNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldNone.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :Nrg.fieldNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:Nrg.fieldNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = Nrg.fieldNone.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :Nrg.fieldNone.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :Nrg.fieldNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownNone.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownNone.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownNone.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownNone.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownNone.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownNone.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownNone.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownNone.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownNone.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :o.ownNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:o.ownNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = o.ownNone.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :o.ownNone.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :o.ownNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceAutoId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownAuto.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownAuto.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownAuto.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownAuto.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownAuto.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownAuto.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownAuto.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceAutoName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownAuto.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownAuto.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownAuto.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownAuto.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownAuto.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownAuto.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownAuto.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceAutoParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownAuto.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownAuto.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownAuto.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownAuto.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownAuto.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownAuto.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownAuto.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceAutoParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownAuto.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownAuto.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownAuto.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownAuto.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownAuto.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownAuto.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownAuto.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceAutoNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownAuto.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownAuto.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownAuto.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :o.ownAuto.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:o.ownAuto.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = o.ownAuto.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :o.ownAuto.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :o.ownAuto.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceFieldId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownField.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownField.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceFieldName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownField.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownField.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceFieldParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownField.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownField.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownField.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownField.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownField.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownField.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownField.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceFieldParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownField.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownField.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownField.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownField.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownField.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownField.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownField.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceFieldNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownField.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownField.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownField.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :o.ownField.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:o.ownField.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = o.ownField.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :o.ownField.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :o.ownField.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void methodId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.getNone().Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.getNone().Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.getNone().Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.getNone().Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.getNone().Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.getNone().Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.getNone().Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void methodName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.getNone().Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.getNone().Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.getNone().Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.getNone().Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.getNone().Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.getNone().Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.getNone().Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Account local1;
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = local1.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = local1.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(local1.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :local1.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:local1.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = local1.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :local1.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Account local1;
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = local1.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = local1.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(local1.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :local1.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:local1.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = local1.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :local1.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Account local1;
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = local1.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = local1.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(local1.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :local1.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:local1.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = local1.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :local1.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Account local1;
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = local1.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = local1.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(local1.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :local1.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:local1.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = local1.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :local1.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void localNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Account local1;
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = local1.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = local1.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(local1.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :local1.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:local1.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = local1.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :local1.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :local1.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.list1[0].Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.list1[0].Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.list1[0].Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.list1[0].Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.list1[0].Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.list1[0].Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.list1[0].Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void listElementName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.list1[0].Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.list1[0].Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.list1[0].Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.list1[0].Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.list1[0].Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.list1[0].Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.list1[0].Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapGetId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.map1.get('a').Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.map1.get('a').Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.map1.get('a').Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.map1.get('a').Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.map1.get('a').Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.map1.get('a').Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.map1.get('a').Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void mapGetName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.map1.get('a').Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.map1.get('a').Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.map1.get('a').Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.map1.get('a').Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.map1.get('a').Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.map1.get('a').Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.map1.get('a').Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterItemId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneItem.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.noneItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.noneItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.noneItem.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.noneItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterItemTextc() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneItem.Text__c;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.noneItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.noneItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.noneItem.Text__c;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.noneItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterItemUprId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneItem.Up__r.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.noneItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.noneItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.noneItem.Up__r.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.noneItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldItemId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldItem.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.fieldItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.fieldItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.fieldItem.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.fieldItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldItemTextc() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldItem.Text__c;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.fieldItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.fieldItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.fieldItem.Text__c;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.fieldItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldItemUprId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldItem.Up__r.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.fieldItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.fieldItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.fieldItem.Up__r.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.fieldItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterItemId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownItem.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownItem.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterItemTextc() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownItem.Text__c;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :o.ownItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:o.ownItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = o.ownItem.Text__c;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :o.ownItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void instanceGetterItemUprId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        Nrg o = new Nrg();
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = o.ownItem.Up__r.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = o.ownItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(o.ownItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :o.ownItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:o.ownItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = o.ownItem.Up__r.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :o.ownItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterObjectText() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneObject.text;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneObject.text == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneObject.text);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.noneObject.text];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.noneObject.text)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.noneObject.text;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.noneObject.text]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterObjectOwnFieldName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneObject.ownField.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneObject.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneObject.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.noneObject.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.noneObject.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.noneObject.ownField.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.noneObject.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticGetterObjectOwnFieldId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.noneObject.ownField.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.noneObject.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.noneObject.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.noneObject.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.noneObject.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.noneObject.ownField.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.noneObject.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldObjectText() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldObject.text;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldObject.text == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldObject.text);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.fieldObject.text];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.fieldObject.text)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.fieldObject.text;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.fieldObject.text]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldObjectOwnFieldName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldObject.ownField.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldObject.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldObject.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.fieldObject.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.fieldObject.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.fieldObject.ownField.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.fieldObject.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void staticFieldObjectOwnFieldId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.fieldObject.ownField.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.fieldObject.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.fieldObject.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.fieldObject.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.fieldObject.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.fieldObject.ownField.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.fieldObject.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterObjectOwnFieldName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodObject.ownField.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodObject.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodObject.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.goodObject.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.goodObject.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.goodObject.ownField.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.goodObject.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterObjectOwnFieldId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodObject.ownField.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodObject.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodObject.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.goodObject.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.goodObject.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.goodObject.ownField.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.goodObject.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterRecordId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodRecord.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodRecord.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodRecord.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.goodRecord.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.goodRecord.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.goodRecord.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.goodRecord.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterRecordName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodRecord.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodRecord.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodRecord.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.goodRecord.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.goodRecord.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.goodRecord.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.goodRecord.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterRecordParentId() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodRecord.Parent.Id;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodRecord.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodRecord.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :Nrg.goodRecord.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:Nrg.goodRecord.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = Nrg.goodRecord.Parent.Id;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE ParentId = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :Nrg.goodRecord.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterRecordParentName() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodRecord.Parent.Name;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodRecord.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodRecord.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :Nrg.goodRecord.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:Nrg.goodRecord.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = Nrg.goodRecord.Parent.Name;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE Site = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE Site = :Nrg.goodRecord.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
    @IsTest
    static void goodGetterRecordNumberOfEmployees() {
        insert new Account(Name = 'p');
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = Nrg.goodRecord.NumberOfEmployees;
                r = '' + v;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nassigned: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.goodRecord.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(Nrg.goodRecord.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :Nrg.goodRecord.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:Nrg.goodRecord.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = Nrg.goodRecord.NumberOfEmployees;
                r = 'rows ' + Database.countQuery('SELECT COUNT() FROM Account WHERE NumberOfEmployees = :v');
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlocal, then a dynamic bind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer n = 0;
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :Nrg.goodRecord.NumberOfEmployees]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT Id FROM Account LIMIT :Nrg.goodRecord.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        System.assert(false, rows);
    }
}
