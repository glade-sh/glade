String rows = 'ROWS';
for (String what : MisRun.OPS) {
    rows += '\n' + what + ': ' + MisRun.op(what, new Account(Name = 'one'));
}
System.assert(false, rows);
