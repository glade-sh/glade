Ring.two();
String r = 'done';
try {
    update new List<Account>{ Ring.a1, Ring.a2 };
} catch (Exception e) {
    r = Ring.said(e);
}
Ring.done(r, Ring.a1);
