@IsTest
private class KeeperT {
    @IsTest
    static void savedByMethod() {
        Keeper.rows = new List<Account>{ new Account(Name = 'a') };
        Keeper.save(Keeper.rows);
        String rows = 'ROWS\noverload: ' + Keeper.pick(Keeper.rows);
        Keeper.rows.clear();
        rows += '\nemptied, instanceof List<Contact>: ' + (((Object) Keeper.rows) instanceof List<Contact>);
        System.assert(false, rows);
    }
    @IsTest
    static void savedByStatement() {
        Keeper.rows = new List<Account>{ new Account(Name = 'a') };
        Keeper.saveStatement(Keeper.rows);
        String rows = 'ROWS\noverload: ' + Keeper.pick(Keeper.rows);
        Keeper.rows.clear();
        rows += '\nemptied, instanceof List<Contact>: ' + (((Object) Keeper.rows) instanceof List<Contact>);
        System.assert(false, rows);
    }
    @IsTest
    static void notSaved() {
        Keeper.rows = new List<Account>{ new Account(Name = 'a') };
        String rows = 'ROWS\noverload: ' + Keeper.pick(Keeper.rows);
        Keeper.rows.clear();
        rows += '\nemptied, instanceof List<Contact>: ' + (((Object) Keeper.rows) instanceof List<Contact>);
        System.assert(false, rows);
    }
    @IsTest
    static void savedItself() {
        Keeper.rows = new List<Account>{ new Account(Name = 'a') };
        insert Keeper.rows;
        String rows = 'ROWS\noverload: ' + Keeper.pick(Keeper.rows);
        Keeper.rows.clear();
        rows += '\nemptied, instanceof List<Contact>: ' + (((Object) Keeper.rows) instanceof List<Contact>);
        System.assert(false, rows);
    }
}
