public class HolRows {
    public static List<SObject> kept;
    public List<Account> accounts;
    public List<SObject> records;
    public Object loosely;
    static void change(List<Account> given, String op) {
        if (op == 'addAccount') { given.add(new Account(Name = 'c')); }
        if (op == 'fieldWrite') { given[0].Name = 'x'; }
        if (op == 'sort') { given.sort(); }
        if (op == 'replaceRow') { given[0] = new Account(Name = 'y'); }
        if (op == 'clear') { given.clear(); }
    }
    static void changeRecords(List<SObject> given, String op) {
        if (op == 'addRecord') { given.add(new Account(Name = 'c')); }
        if (op == 'put') { given[0].put('Name', 'x'); }
    }
    static String names(List<SObject> rows) { String all = ''; for (SObject row : rows) { all += row.get('Name'); } return all; }
    public static String run(String op) {
        List<Account> local = new List<Account>{ new Account(Name = 'b'), new Account(Name = 'a') }; kept = local; Account first = local[0];
        HolRows box = new HolRows(); box.accounts = local; box.records = local; box.loosely = local; Map<String, List<Account>> named = new Map<String, List<Account>>{ 'k' => local };
        change(local, op); changeRecords(box.records, op);
        return 'local ' + names(local) + ' static ' + names(kept) + ' accounts ' + names(box.accounts) + ' records ' + names(box.records) + ' object ' + names((List<Account>) box.loosely) + ' map ' + names(named.get('k')) + ' first row ' + first.Name;
    }
}
