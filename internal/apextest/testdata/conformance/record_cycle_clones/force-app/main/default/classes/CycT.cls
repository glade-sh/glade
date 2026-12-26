@IsTest
private class CycT {
    @IsTest
    static void none() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one;
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void clonePlain() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone();
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneFalseFalse() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, false);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneFalseTrue() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneTrueTrue() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(true, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneFalseTrueTrueTrue() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, true, true, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneTrueFalse() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(true, false);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void cloneTwice() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, true).clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void asSObject() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = (Account) ((SObject) one).clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void handed() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = CycHolder.handed(one);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listDeep() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one, two }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listDeepOnlyOne() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listDeepFlags() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one, two }.deepClone(true, true, true)[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listSObjectDeep() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = (Account) new List<SObject>{ one, two }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listClone() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one, two }.clone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void listNew() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>(new List<Account>{ one, two })[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void mapDeep() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new Map<Integer, Account>{ 1 => one }.deepClone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void mapDeepBoth() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new Map<Integer, Account>{ 1 => one, 2 => two }.deepClone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void mapClone() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new Map<Integer, Account>{ 1 => one }.clone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void setClone() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>(new Set<Account>{ one }.clone())[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void oneWayCloneFalseFalse() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        Account copy = one.clone(false, false);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void threeCloneFalseFalse() {
        Account one = new Account(Name = 'one');
        Account three = new Account(Name = 'three', Parent = one);
        Account two = new Account(Name = 'two', Parent = three);
        one.Parent = two;
        Account copy = one.clone(false, false);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void selfCloneFalseFalse() {
        Account one = new Account(Name = 'one');
        one.Parent = one;
        Account two = one;
        Account copy = one.clone(false, false);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void oneWayCloneFalseTrue() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        Account copy = one.clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void threeCloneFalseTrue() {
        Account one = new Account(Name = 'one');
        Account three = new Account(Name = 'three', Parent = one);
        Account two = new Account(Name = 'two', Parent = three);
        one.Parent = two;
        Account copy = one.clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void selfCloneFalseTrue() {
        Account one = new Account(Name = 'one');
        one.Parent = one;
        Account two = one;
        Account copy = one.clone(false, true);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void oneWayListDeep() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        Account copy = new List<Account>{ one, two }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void threeListDeep() {
        Account one = new Account(Name = 'one');
        Account three = new Account(Name = 'three', Parent = one);
        Account two = new Account(Name = 'two', Parent = three);
        one.Parent = two;
        Account copy = new List<Account>{ one, two }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void selfListDeep() {
        Account one = new Account(Name = 'one');
        one.Parent = one;
        Account two = one;
        Account copy = new List<Account>{ one, two }.deepClone()[0];
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void oneWayMapDeep() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        Account copy = new Map<Integer, Account>{ 1 => one }.deepClone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void threeMapDeep() {
        Account one = new Account(Name = 'one');
        Account three = new Account(Name = 'three', Parent = one);
        Account two = new Account(Name = 'two', Parent = three);
        one.Parent = two;
        Account copy = new Map<Integer, Account>{ 1 => one }.deepClone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void selfMapDeep() {
        Account one = new Account(Name = 'one');
        one.Parent = one;
        Account two = one;
        Account copy = new Map<Integer, Account>{ 1 => one }.deepClone().get(1);
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void idsCloneTrueTrue() {
        Account one = new Account(Id = '001000000000001AAA', Name = 'one');
        Account two = new Account(Id = '001000000000002AAA', Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(true, true);
        String ids = copy.Id + ' ' + copy.Parent?.Id + ' ' + copy.Parent?.Parent?.Id;
        System.assert(false, CycRun.look(copy, one, two) + '\nids: ' + ids.replace('001000000000001AAA', 'first').replace('001000000000002AAA', 'second'));
    }
    @IsTest
    static void idsCloneFalseTrue() {
        Account one = new Account(Id = '001000000000001AAA', Name = 'one');
        Account two = new Account(Id = '001000000000002AAA', Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, true);
        String ids = copy.Id + ' ' + copy.Parent?.Id + ' ' + copy.Parent?.Parent?.Id;
        System.assert(false, CycRun.look(copy, one, two) + '\nids: ' + ids.replace('001000000000001AAA', 'first').replace('001000000000002AAA', 'second'));
    }
    @IsTest
    static void idsListDeepFlags() {
        Account one = new Account(Id = '001000000000001AAA', Name = 'one');
        Account two = new Account(Id = '001000000000002AAA', Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one, two }.deepClone(true, true, true)[0];
        String ids = copy.Id + ' ' + copy.Parent?.Id + ' ' + copy.Parent?.Parent?.Id;
        System.assert(false, CycRun.look(copy, one, two) + '\nids: ' + ids.replace('001000000000001AAA', 'first').replace('001000000000002AAA', 'second'));
    }
    @IsTest
    static void idsListDeep() {
        Account one = new Account(Id = '001000000000001AAA', Name = 'one');
        Account two = new Account(Id = '001000000000002AAA', Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = new List<Account>{ one, two }.deepClone()[0];
        String ids = copy.Id + ' ' + copy.Parent?.Id + ' ' + copy.Parent?.Parent?.Id;
        System.assert(false, CycRun.look(copy, one, two) + '\nids: ' + ids.replace('001000000000001AAA', 'first').replace('001000000000002AAA', 'second'));
    }
    @IsTest
    static void listDeepNeighbours() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        List<Account> copies = new List<Account>{ one, two, one }.deepClone();
        System.assert(false, 'ROWS\ncopies[0].Parent is copies[1]: ' + (copies[0].Parent === copies[1]) + '\ncopies[1].Parent is copies[0]: ' + (copies[1].Parent === copies[0]) + '\ncopies[2] is copies[0]: ' + (copies[2] === copies[0]) + '\ncopies[2].Parent is copies[0].Parent: ' + (copies[2].Parent === copies[0].Parent));
    }
    @IsTest
    static void mapDeepNeighbours() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Map<Integer, Account> copies = new Map<Integer, Account>{ 1 => one, 2 => two, 3 => one }.deepClone();
        System.assert(false, 'ROWS\ncopies1.Parent is copies2: ' + (copies.get(1).Parent === copies.get(2)) + '\ncopies2.Parent is copies1: ' + (copies.get(2).Parent === copies.get(1)) + '\ncopies3 is copies1: ' + (copies.get(3) === copies.get(1)));
    }
    @IsTest
    static void sharedParentDeep() {
        Account parent = new Account(Name = 'parent');
        List<Contact> copies = new List<Contact>{ new Contact(LastName = 'a', Account = parent), new Contact(LastName = 'b', Account = parent) }.deepClone();
        Boolean one = copies[0].Account === copies[1].Account;
        copies[0].Account.Name = 'changed';
        System.assert(false, 'ROWS\none parent in both copies: ' + one + '\nother copy: ' + copies[1].Account.Name + '\noriginal: ' + parent.Name);
    }
    @IsTest
    static void twoWaysOneRecord() {
        Account far = new Account(Name = 'far');
        Contact c = new Contact(LastName = 'c', Account = new Account(Name = 'near', Parent = far), ReportsTo = new Contact(LastName = 'r', Account = far));
        Contact copy = c.clone(false, true);
        Boolean one = copy.Account.Parent === copy.ReportsTo.Account;
        copy.Account.Parent.Name = 'changed';
        System.assert(false, 'ROWS\none record twice in the copy: ' + one + '\nother way: ' + copy.ReportsTo.Account.Name + '\noriginal: ' + far.Name);
    }
    @IsTest
    static void throughStatic() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        CycHolder.kept = one;
        CycHolder box = new CycHolder();
        box.held = CycHolder.kept.clone(false, true);
        System.assert(false, CycRun.look(box.held, CycHolder.kept, two));
    }
    @IsTest
    static void clonedSetName() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two');
        one.Parent = two;
        two.Parent = one;
        Account copy = one.clone(false, true);
        copy.Parent = new Account(Name = 'new');
        System.assert(false, CycRun.look(copy, one, two));
    }
    @IsTest
    static void writeThroughNullParent() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two', Parent = one);
        String seen = 'nothing';
        try {
            one.Parent.Name = 'written';
        } catch (Exception e) {
            seen = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, 'ROWS\nthrown: ' + seen);
    }
    @IsTest
    static void writeThroughNullGrandParent() {
        Account one = new Account(Name = 'one');
        Account two = new Account(Name = 'two', Parent = one);
        String seen = 'nothing';
        try {
            two.Parent.Parent.Name = 'written';
        } catch (Exception e) {
            seen = e.getTypeName() + ' ' + e.getMessage();
        }
        System.assert(false, 'ROWS\nthrown: ' + seen);
    }
}
