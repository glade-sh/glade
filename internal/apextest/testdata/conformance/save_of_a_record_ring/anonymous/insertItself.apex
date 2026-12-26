Account s = new Account(Name = 'three');
s.Parent = s;
String r = 'done';
try {
    insert s;
} catch (Exception e) {
    r = Ring.said(e);
}
Ring.done(r, s);
