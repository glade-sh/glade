String rows = 'ROWS';
{
    String r = 'done';
    try {
        Account a = Chg.queried();
        try {
            a.Contacts[0] = Chg.x();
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
        try {
            a.Contacts.set(0, Chg.x());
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
        try {
            a.Contacts.add(Chg.x());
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
        try {
            a.Contacts.add(0, Chg.x());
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
        try {
            r = Chg.names(new List<SObject>{ a.Contacts.remove(0) });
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
        try {
            a.Contacts.clear();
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
        try {
            a.Contacts.sort();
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
        try {
            a.Contacts.addAll(new List<Contact>{ Chg.x() });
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
        try {
            a.Contacts[0] = null;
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
        try {
            a.Contacts[0] = a.Contacts[2];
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
        try {
            a.Contacts[0].LastName = 'x';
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
        try {
            a.Contacts[0].put('LastName', 'x');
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
        try {
            a.Contacts[0].LastName += 'x';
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
        try {
            for (Contact c : a.Contacts) {
                c.LastName += '!';
            }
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
        try {
            r = (a.Contacts === a.Contacts) + ' ' + (a.Contacts[0] === a.Contacts[0]);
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
