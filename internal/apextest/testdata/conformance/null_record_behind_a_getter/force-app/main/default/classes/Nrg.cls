public class Nrg {
    public static Integer asked = 0;
    public static Account none { get { asked++; return null; } }
    public static Account autoNone { get; set; }
    public static Account fieldNone;
    public static NrgItem__c noneItem { get { asked++; return null; } }
    public static NrgItem__c fieldItem;
    public static Nrg noneObject { get { asked++; return null; } }
    public static Nrg fieldObject;
    public static Nrg goodObject { get { asked++; return new Nrg(); } }
    public static Account goodRecord { get { asked++; return new Account(); } }
    public static List<Account> list1 = new List<Account>{ null };
    public static Map<String, Account> map1 = new Map<String, Account>();
    public Account ownNone { get { asked++; return null; } }
    public NrgItem__c ownItem { get { asked++; return null; } }
    public Account ownAuto { get; set; }
    public Account ownField;
    public String text;
    public static Account getNone() {
        asked++;
        return null;
    }
    public static String take(Object given) {
        return 'took ' + given;
    }
    public static String inStaticGetterId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Id;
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
                r = none.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :none.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:none.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = none.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :none.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Name;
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
                r = none.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :none.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:none.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = none.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :none.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Parent.Id;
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
                r = none.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :none.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:none.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = none.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :none.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Parent.Name;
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
                r = none.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :none.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:none.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = none.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :none.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.NumberOfEmployees;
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
                r = none.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :none.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:none.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = none.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :none.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :none.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticAutoId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = autoNone.Id;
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
                r = autoNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(autoNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :autoNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:autoNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = autoNone.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :autoNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticAutoName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = autoNone.Name;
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
                r = autoNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(autoNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :autoNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:autoNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = autoNone.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :autoNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticAutoParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = autoNone.Parent.Id;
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
                r = autoNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(autoNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :autoNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:autoNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = autoNone.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :autoNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticAutoParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = autoNone.Parent.Name;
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
                r = autoNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(autoNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :autoNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:autoNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = autoNone.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :autoNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticAutoNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = autoNone.NumberOfEmployees;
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
                r = autoNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(autoNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :autoNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:autoNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = autoNone.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :autoNone.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :autoNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldNone.Id;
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
                r = fieldNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :fieldNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:fieldNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = fieldNone.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :fieldNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldNone.Name;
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
                r = fieldNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :fieldNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:fieldNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = fieldNone.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :fieldNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldNone.Parent.Id;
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
                r = fieldNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :fieldNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:fieldNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = fieldNone.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :fieldNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldNone.Parent.Name;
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
                r = fieldNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :fieldNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:fieldNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = fieldNone.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :fieldNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldNone.NumberOfEmployees;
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
                r = fieldNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :fieldNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:fieldNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = fieldNone.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :fieldNone.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :fieldNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inMethodId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = getNone().Id;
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
                r = getNone().Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(getNone().Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :getNone().Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:getNone().Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = getNone().Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :getNone().Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inMethodName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = getNone().Name;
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
                r = getNone().Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(getNone().Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :getNone().Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:getNone().Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = getNone().Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :getNone().Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inOwnClassNameId() {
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
        return rows;
    }
    public static String inOwnClassNameName() {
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
        return rows;
    }
    public static String inOwnClassNameParentId() {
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
        return rows;
    }
    public static String inOwnClassNameParentName() {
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
        return rows;
    }
    public static String inOwnClassNameNumberOfEmployees() {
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
        return rows;
    }
    public static String inStaticGetterItemId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneItem.Id;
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
                r = noneItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :noneItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:noneItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = noneItem.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :noneItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterItemTextc() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneItem.Text__c;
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
                r = noneItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :noneItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:noneItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = noneItem.Text__c;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :noneItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterItemUprId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneItem.Up__r.Id;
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
                r = noneItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :noneItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:noneItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = noneItem.Up__r.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :noneItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldItemId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldItem.Id;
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
                r = fieldItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :fieldItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:fieldItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = fieldItem.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :fieldItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldItemTextc() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldItem.Text__c;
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
                r = fieldItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :fieldItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:fieldItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = fieldItem.Text__c;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :fieldItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticFieldItemUprId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldItem.Up__r.Id;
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
                r = fieldItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :fieldItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:fieldItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = fieldItem.Up__r.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :fieldItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterObjectText() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneObject.text;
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
                r = noneObject.text == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneObject.text);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :noneObject.text];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:noneObject.text)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = noneObject.text;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :noneObject.text]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterObjectOwnFieldName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneObject.ownField.Name;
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
                r = noneObject.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneObject.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :noneObject.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:noneObject.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = noneObject.ownField.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :noneObject.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public static String inStaticGetterObjectOwnFieldId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = noneObject.ownField.Id;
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
                r = noneObject.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(noneObject.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :noneObject.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:noneObject.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = noneObject.ownField.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :noneObject.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticGetterId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Id;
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
                r = none.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :none.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:none.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = none.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :none.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticGetterName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Name;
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
                r = none.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :none.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:none.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = none.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :none.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticGetterParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Parent.Id;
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
                r = none.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :none.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:none.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = none.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :none.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticGetterParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.Parent.Name;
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
                r = none.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :none.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:none.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = none.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :none.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticGetterNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = none.NumberOfEmployees;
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
                r = none.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(none.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :none.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:none.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = none.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :none.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :none.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownNone.Id;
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
                r = ownNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownNone.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownNone.Name;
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
                r = ownNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownNone.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownNone.Parent.Id;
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
                r = ownNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownNone.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownNone.Parent.Name;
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
                r = ownNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownNone.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownNone.NumberOfEmployees;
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
                r = ownNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :ownNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:ownNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = ownNone.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :ownNone.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :ownNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisGetterId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownNone.Id;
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
                r = this.ownNone.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownNone.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :this.ownNone.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:this.ownNone.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = this.ownNone.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :this.ownNone.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisGetterName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownNone.Name;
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
                r = this.ownNone.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownNone.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :this.ownNone.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:this.ownNone.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = this.ownNone.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :this.ownNone.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisGetterParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownNone.Parent.Id;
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
                r = this.ownNone.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownNone.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :this.ownNone.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:this.ownNone.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = this.ownNone.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :this.ownNone.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisGetterParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownNone.Parent.Name;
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
                r = this.ownNone.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownNone.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :this.ownNone.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:this.ownNone.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = this.ownNone.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :this.ownNone.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisGetterNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownNone.NumberOfEmployees;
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
                r = this.ownNone.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownNone.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :this.ownNone.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:this.ownNone.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = this.ownNone.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :this.ownNone.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :this.ownNone.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceAutoId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownAuto.Id;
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
                r = ownAuto.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownAuto.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownAuto.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownAuto.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownAuto.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownAuto.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceAutoName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownAuto.Name;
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
                r = ownAuto.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownAuto.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownAuto.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownAuto.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownAuto.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownAuto.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceAutoParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownAuto.Parent.Id;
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
                r = ownAuto.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownAuto.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownAuto.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownAuto.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownAuto.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownAuto.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceAutoParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownAuto.Parent.Name;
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
                r = ownAuto.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownAuto.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownAuto.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownAuto.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownAuto.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownAuto.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceAutoNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownAuto.NumberOfEmployees;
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
                r = ownAuto.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownAuto.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :ownAuto.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:ownAuto.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = ownAuto.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :ownAuto.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :ownAuto.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceFieldId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownField.Id;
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
                r = ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownField.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceFieldName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownField.Name;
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
                r = ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownField.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceFieldParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownField.Parent.Id;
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
                r = ownField.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownField.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownField.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownField.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownField.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownField.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceFieldParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownField.Parent.Name;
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
                r = ownField.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownField.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownField.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownField.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownField.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownField.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceFieldNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownField.NumberOfEmployees;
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
                r = ownField.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownField.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :ownField.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:ownField.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = ownField.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :ownField.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :ownField.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisFieldId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownField.Id;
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
                r = this.ownField.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownField.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :this.ownField.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:this.ownField.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = this.ownField.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :this.ownField.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisFieldName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownField.Name;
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
                r = this.ownField.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownField.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :this.ownField.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:this.ownField.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = this.ownField.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :this.ownField.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisFieldParentId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownField.Parent.Id;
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
                r = this.ownField.Parent.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownField.Parent.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :this.ownField.Parent.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:this.ownField.Parent.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = this.ownField.Parent.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :this.ownField.Parent.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisFieldParentName() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownField.Parent.Name;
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
                r = this.ownField.Parent.Name == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownField.Parent.Name);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :this.ownField.Parent.Name];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:this.ownField.Parent.Name)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = this.ownField.Parent.Name;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :this.ownField.Parent.Name]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onThisFieldNumberOfEmployees() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = this.ownField.NumberOfEmployees;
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
                r = this.ownField.NumberOfEmployees == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(this.ownField.NumberOfEmployees);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees = :this.ownField.NumberOfEmployees];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE NumberOfEmployees IN (:this.ownField.NumberOfEmployees)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Integer v = this.ownField.NumberOfEmployees;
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
                for (Account a : [SELECT Id FROM Account WHERE NumberOfEmployees = :this.ownField.NumberOfEmployees]) {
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
                r = 'rows ' + [SELECT Id FROM Account LIMIT :this.ownField.NumberOfEmployees].size();
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nlimit: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterItemId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownItem.Id;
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
                r = ownItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownItem.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterItemTextc() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownItem.Text__c;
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
                r = ownItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :ownItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:ownItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = ownItem.Text__c;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :ownItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onInstanceGetterItemUprId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = ownItem.Up__r.Id;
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
                r = ownItem.Up__r.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(ownItem.Up__r.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :ownItem.Up__r.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:ownItem.Up__r.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = ownItem.Up__r.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :ownItem.Up__r.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticFieldItemId() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldItem.Id;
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
                r = fieldItem.Id == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldItem.Id);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId = :fieldItem.Id];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE ParentId IN (:fieldItem.Id)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Id v = fieldItem.Id;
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
                for (Account a : [SELECT Id FROM Account WHERE ParentId = :fieldItem.Id]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
    public String onStaticFieldItemTextc() {
        String rows = 'ROWS';
        {
            Nrg.asked = 0;
            String r = '';
            try {
                Object v = fieldItem.Text__c;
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
                r = fieldItem.Text__c == null ? 'null' : 'other';
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nif: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = Nrg.take(fieldItem.Text__c);
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nargument: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site = :fieldItem.Text__c];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                r = 'rows ' + [SELECT COUNT() FROM Account WHERE Site IN (:fieldItem.Text__c)];
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nbind in a list: ' + r + ' asked ' + Nrg.asked;
        }
        {
            Nrg.asked = 0;
            String r = '';
            try {
                String v = fieldItem.Text__c;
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
                for (Account a : [SELECT Id FROM Account WHERE Site = :fieldItem.Text__c]) {
                    n++;
                }
                r = 'turns ' + n;
            } catch (Exception e) {
                r = e.getTypeName() + ' ' + e.getMessage();
            }
            rows += '\nquery of a loop: ' + r + ' asked ' + Nrg.asked;
        }
        return rows;
    }
}
