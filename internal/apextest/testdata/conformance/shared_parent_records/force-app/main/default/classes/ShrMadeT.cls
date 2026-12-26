@IsTest
private class ShrMadeT {
    @IsTest
    static void same() {
        Contact a = ShrRun.made();
        Contact b = a;
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void clonePlain() {
        Contact a = ShrRun.made();
        Contact b = a.clone();
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void cloneFalseFalse() {
        Contact a = ShrRun.made();
        Contact b = a.clone(false, false);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void cloneTrueFalse() {
        Contact a = ShrRun.made();
        Contact b = a.clone(true, false);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void cloneFalseTrue() {
        Contact a = ShrRun.made();
        Contact b = a.clone(false, true);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void cloneTrueTrue() {
        Contact a = ShrRun.made();
        Contact b = a.clone(true, true, true, true);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void asSObject() {
        Contact a = ShrRun.made();
        Contact b = (Contact) ((SObject) a).clone(false, false);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void listClone() {
        Contact a = ShrRun.made();
        Contact b = new List<Contact>{ a }.clone()[0];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void listNew() {
        Contact a = ShrRun.made();
        Contact b = new List<Contact>(new List<Contact>{ a })[0];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void listDeep() {
        Contact a = ShrRun.made();
        Contact b = new List<Contact>{ a }.deepClone()[0];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void listDeepFlags() {
        Contact a = ShrRun.made();
        Contact b = new List<Contact>{ a }.deepClone(true, true, true)[0];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void mapClone() {
        Contact a = ShrRun.made();
        Contact b = new Map<Integer, Contact>{ 1 => a }.clone().get(1);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void mapDeep() {
        Contact a = ShrRun.made();
        Contact b = new Map<Integer, Contact>{ 1 => a }.deepClone().get(1);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void setClone() {
        Contact a = ShrRun.made();
        Contact b = new List<Contact>(new Set<Contact>{ a }.clone())[0];
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void cloneOfClone() {
        Contact a = ShrRun.made();
        Contact b = a.clone(false, false).clone(false, false);
        System.assert(false, 'ROWS\ntwo: ' + ShrRun.two(a, b) + '');
    }
    @IsTest
    static void parentReplaced() {
        Contact a = ShrRun.made();
        Contact b = a.clone(false, false);
        b.Account = new Account(Name = 'other');
        System.assert(false, 'ROWS\nparents: ' + a.Account.Name + ' / ' + b.Account.Name);
    }
    @IsTest
    static void parentGiven() {
        Account parent = new Account(Name = 'acc');
        Contact a = new Contact(LastName = 'a', Account = parent);
        Contact b = new Contact(LastName = 'b');
        b.putSObject('Account', parent);
        Boolean one = a.Account === parent && b.Account === parent && a.getSObject('Account') === parent;
        String seen = ShrRun.two(a, b);
        System.assert(false, 'ROWS\nthe record that was given: ' + one + '\ntwo: ' + seen + '\nparent: ' + parent.Name);
    }
    @IsTest
    static void fieldsMap() {
        Contact a = ShrRun.made();
        Account got = (Account) a.getPopulatedFieldsAsMap().get('Account');
        Boolean one = got === a.Account;
        got.Name = 'changed';
        System.assert(false, 'ROWS\none: ' + one + '\nrecord: ' + a.Account.Name);
    }
    @IsTest
    static void fieldsMapOfClone() {
        Contact a = ShrRun.made();
        Contact b = a.clone(false, false);
        Account got = (Account) b.getPopulatedFieldsAsMap().get('Account');
        got.Name = 'changed';
        System.assert(false, 'ROWS\noriginal: ' + a.Account.Name + '\nclone: ' + b.Account.Name);
    }
}
