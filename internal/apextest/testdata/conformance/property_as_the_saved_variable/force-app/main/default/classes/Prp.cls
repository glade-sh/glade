public class Prp {
    public static String log = '';
    public static Account keptOne;
    public static List<Account> keptMany;
    public static Account one { get { log += 'get '; return keptOne; } set { log += 'set '; keptOne = value; } }
    public static List<Account> many { get { log += 'get '; return keptMany; } set { log += 'set '; keptMany = value; } }
    public Account ownOne { get { log += 'get '; return keptOne; } set { log += 'set '; keptOne = value; } }
    public List<Account> ownMany { get { log += 'get '; return keptMany; } set { log += 'set '; keptMany = value; } }
    public static Account first;
    public static void start(String how) {
        first = new Account(Name = 'a');
        if (how == 'stored') {
            insert first;
            first.Site = 'new';
        }
        keptOne = first;
        keptMany = new List<Account>{ first };
        log = '';
    }
    public static String state(Boolean isList) {
        Account now = isList ? keptMany[0] : keptOne;
        return '[' + log.trim() + '] Id ' + (now.Id != null) + ', same record ' + (now === first) + ', stored ' + [SELECT COUNT() FROM Account];
    }
    public static void one0() {
        insert one;
    }
    public static void one1() {
        Database.insert(one);
    }
    public static void one2() {
        update one;
    }
    public static void one3() {
        upsert one;
    }
    public static void one4() {
        upsert one;
    }
    public static void one5() {
        delete one;
    }
    public static void many0() {
        insert many;
    }
    public static void many1() {
        Database.insert(many);
    }
    public static void many2() {
        update many;
    }
    public static void many3() {
        upsert many;
    }
    public static void many4() {
        upsert many;
    }
    public static void many5() {
        delete many;
    }
    public void ownOne0() {
        insert this.ownOne;
    }
    public void ownOne1() {
        Database.insert(this.ownOne);
    }
    public void ownOne2() {
        update this.ownOne;
    }
    public void ownOne3() {
        upsert this.ownOne;
    }
    public void ownOne4() {
        upsert this.ownOne;
    }
    public void ownOne5() {
        delete this.ownOne;
    }
    public void ownMany0() {
        insert this.ownMany;
    }
    public void ownMany1() {
        Database.insert(this.ownMany);
    }
    public void ownMany2() {
        update this.ownMany;
    }
    public void ownMany3() {
        upsert this.ownMany;
    }
    public void ownMany4() {
        upsert this.ownMany;
    }
    public void ownMany5() {
        delete this.ownMany;
    }
    public void bareOne0() {
        insert ownOne;
    }
    public void bareOne1() {
        Database.insert(ownOne);
    }
    public void bareOne2() {
        update ownOne;
    }
    public void bareOne3() {
        upsert ownOne;
    }
    public void bareOne4() {
        upsert ownOne;
    }
    public void bareOne5() {
        delete ownOne;
    }
}
