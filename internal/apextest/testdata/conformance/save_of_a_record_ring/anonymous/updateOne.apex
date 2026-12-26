Ring.two();
String r = 'done';
try {
    update Ring.a1;
} catch (Exception e) {
    r = Ring.said(e);
}
Ring.done(r, Ring.a1);
