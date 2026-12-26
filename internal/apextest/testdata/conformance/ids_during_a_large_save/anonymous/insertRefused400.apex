List<Account> held = IdsRun.make(401);
IdsRun.rows = held.clone();
IdsRun.how = 'refuse 400';
String r = 'done';
try {
    insert held;
} catch (Exception e) {
    r = IdsRun.said(e);
}
System.assert(false, IdsRun.finish(r, held));
