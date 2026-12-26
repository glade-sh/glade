String rows = 'ROWS';
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0] = Chg.x();
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nelement: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.set(0, Chg.x());
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nset: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.add(Chg.x());
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nadd: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.add(0, Chg.x());
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nadd at 0: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            r = Chg.names(new List<SObject>{ held.remove(0) });
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nremove: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.clear();
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nclear: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.sort();
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nsort: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held.addAll(new List<Contact>{ Chg.x() });
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\naddAll: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0] = null;
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nelement null: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0] = held[2];
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nelement moved: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0].LastName = 'x';
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nfield of a row: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0].put('LastName', 'x');
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nfield of a row by put: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            held[0].LastName += 'x';
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nfield of a row added to: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            for (Contact c : held) {
                c.LastName += '!';
            }
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nfield of each row: ' + r;
}
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        List<Contact> held = a.Contacts;
        try {
            r = (held === held) + ' ' + (held[0] === held[0]);
            r += ' | held ' + Chg.names(held);
        } catch (Exception thrown) {
            r = Chg.said(thrown);
        }
        r += Chg.told(a);
    } catch (Exception e) {
        r += ' then ' + Chg.said(e);
    }
    rows += '\nsame list, same row: ' + r;
}
System.assert(false, rows);
