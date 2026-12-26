String rows = 'ROWS';
for (String what : MisRun.OPS) {
    rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one', ParentId = '001000000000001AAA'));
}
System.assert(false, rows);
