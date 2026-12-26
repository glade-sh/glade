Ring.two();
Account c = Ring.a1.clone(false, true);
String r = 'done';
try {
    insert c;
} catch (Exception e) {
    r = Ring.said(e);
}
Ring.done(r, c);
