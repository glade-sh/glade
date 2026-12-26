@IsTest
private class ChgT {
    @IsTest
    static void queriedDirect() {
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
    }
    @IsTest
    static void queriedHeld() {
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
    }
    @IsTest
    static void queriedGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                    a.getSObjects('Contacts').add(Chg.x());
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
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                    a.getSObjects('Contacts').clear();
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
                    a.getSObjects('Contacts').sort();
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
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                    a.getSObjects('Contacts')[0] = null;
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
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void queriedHeldGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
                try {
                    held.addAll(new List<SObject>{ Chg.x() });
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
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
            rows += '\nfield of a row: ' + r;
        }
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                List<SObject> held = a.getSObjects('Contacts');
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
                List<SObject> held = a.getSObjects('Contacts');
                try {
                    held[0].put('LastName', held[0].get('LastName') + 'x');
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
                List<SObject> held = a.getSObjects('Contacts');
                try {
                    for (SObject c : held) {
                        c.put('LastName', c.get('LastName') + '!');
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
                List<SObject> held = a.getSObjects('Contacts');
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
    }
    @IsTest
    static void queriedInList() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0] = Chg.x();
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.set(0, Chg.x());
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.add(Chg.x());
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.add(0, Chg.x());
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
                List<Account> all = new List<Account>{ a };
                try {
                    r = Chg.names(new List<SObject>{ all[0].Contacts.remove(0) });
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.clear();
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.sort();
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts.addAll(new List<Contact>{ Chg.x() });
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0] = null;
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0] = all[0].Contacts[2];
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0].LastName = 'x';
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0].put('LastName', 'x');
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
                List<Account> all = new List<Account>{ a };
                try {
                    all[0].Contacts[0].LastName += 'x';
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
                List<Account> all = new List<Account>{ a };
                try {
                    for (Contact c : all[0].Contacts) {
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
                List<Account> all = new List<Account>{ a };
                try {
                    r = (all[0].Contacts === all[0].Contacts) + ' ' + (all[0].Contacts[0] === all[0].Contacts[0]);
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
    }
    @IsTest
    static void queriedInMap() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0] = Chg.x();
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.set(0, Chg.x());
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.add(Chg.x());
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.add(0, Chg.x());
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    r = Chg.names(new List<SObject>{ all.get('k').Contacts.remove(0) });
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.clear();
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.sort();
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts.addAll(new List<Contact>{ Chg.x() });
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0] = null;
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0] = all.get('k').Contacts[2];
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0].LastName = 'x';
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0].put('LastName', 'x');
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    all.get('k').Contacts[0].LastName += 'x';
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    for (Contact c : all.get('k').Contacts) {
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
                Map<String, Account> all = new Map<String, Account>{ 'k' => a };
                try {
                    r = (all.get('k').Contacts === all.get('k').Contacts) + ' ' + (all.get('k').Contacts[0] === all.get('k').Contacts[0]);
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
    }
    @IsTest
    static void queriedLoop() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                try {
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0] = Chg.x();
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.set(0, Chg.x());
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.add(Chg.x());
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.add(0, Chg.x());
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        r = Chg.names(new List<SObject>{ e.Contacts.remove(0) });
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.clear();
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.sort();
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts.addAll(new List<Contact>{ Chg.x() });
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0] = null;
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0] = e.Contacts[2];
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0].LastName = 'x';
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0].put('LastName', 'x');
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        e.Contacts[0].LastName += 'x';
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        for (Contact c : e.Contacts) {
                            c.LastName += '!';
                        }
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
                    for (Account e : new List<Account>{ a }) {
                        r = (e.Contacts === e.Contacts) + ' ' + (e.Contacts[0] === e.Contacts[0]);
                    }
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
    }
    @IsTest
    static void queriedHeldLoop() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                try {
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0] = Chg.x();
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.set(0, Chg.x());
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.add(Chg.x());
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.add(0, Chg.x());
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        r = Chg.names(new List<SObject>{ held.remove(0) });
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.clear();
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.sort();
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held.addAll(new List<Contact>{ Chg.x() });
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0] = null;
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0] = held[2];
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0].LastName = 'x';
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0].put('LastName', 'x');
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        held[0].LastName += 'x';
                        r += ' held ' + Chg.names(held);
                    }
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        for (Contact c : held) {
                            c.LastName += '!';
                        }
                        r += ' held ' + Chg.names(held);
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
                    for (Account e : new List<Account>{ a }) {
                        List<Contact> held = e.Contacts;
                        r = (held === held) + ' ' + (held[0] === held[0]);
                        r += ' held ' + Chg.names(held);
                    }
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
    }
    @IsTest
    static void queriedLoopQuery() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0] = Chg.x();
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.set(0, Chg.x());
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.add(Chg.x());
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.add(0, Chg.x());
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        r = Chg.names(new List<SObject>{ e.Contacts.remove(0) });
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.clear();
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.sort();
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts.addAll(new List<Contact>{ Chg.x() });
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0] = null;
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0] = e.Contacts[2];
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0].LastName = 'x';
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0].put('LastName', 'x');
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        e.Contacts[0].LastName += 'x';
                    }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        for (Contact c : e.Contacts) {
                            c.LastName += '!';
                        }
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
                Id p = Chg.stored(3);
                Account a;
                try {
                    for (Account e : [SELECT Id, Name, (SELECT Id, LastName FROM Contacts ORDER BY LastName DESC) FROM Account WHERE Id = :p]) {
                        a = e;
                        r = (e.Contacts === e.Contacts) + ' ' + (e.Contacts[0] === e.Contacts[0]);
                    }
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
    }
    @IsTest
    static void queriedCast() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.queried();
                try {
                    ((List<SObject>) a.Contacts)[0] = Chg.x();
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
                    ((List<SObject>) a.Contacts).set(0, Chg.x());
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
                    ((List<SObject>) a.Contacts).add(Chg.x());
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
                    ((List<SObject>) a.Contacts).add(0, Chg.x());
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
                    r = Chg.names(new List<SObject>{ ((List<SObject>) a.Contacts).remove(0) });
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
                    ((List<SObject>) a.Contacts).clear();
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
                    ((List<SObject>) a.Contacts).sort();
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
                    ((List<SObject>) a.Contacts).addAll(new List<SObject>{ Chg.x() });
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
                    ((List<SObject>) a.Contacts)[0] = null;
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
                    ((List<SObject>) a.Contacts)[0] = ((List<SObject>) a.Contacts)[2];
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
                    ((List<SObject>) a.Contacts)[0].put('LastName', 'x');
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
                    ((List<SObject>) a.Contacts)[0].put('LastName', 'x');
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
                    ((List<SObject>) a.Contacts)[0].put('LastName', ((List<SObject>) a.Contacts)[0].get('LastName') + 'x');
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
                    for (SObject c : ((List<SObject>) a.Contacts)) {
                        c.put('LastName', c.get('LastName') + '!');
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
                    r = (((List<SObject>) a.Contacts) === ((List<SObject>) a.Contacts)) + ' ' + (((List<SObject>) a.Contacts)[0] === ((List<SObject>) a.Contacts)[0]);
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
    }
    @IsTest
    static void readBeforeDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
    }
    @IsTest
    static void readBeforeHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
                Account a = Chg.readBefore();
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
    }
    @IsTest
    static void readBeforeGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.readBefore();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.readBefore();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.readBefore();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.readBefore();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void dynamicQueryDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
    }
    @IsTest
    static void dynamicQueryHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
                Account a = Chg.dynamicQuery();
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
    }
    @IsTest
    static void dynamicQueryGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.dynamicQuery();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.dynamicQuery();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.dynamicQuery();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.dynamicQuery();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void emptyDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
    }
    @IsTest
    static void emptyHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
                Account a = Chg.empty();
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
    }
    @IsTest
    static void emptyGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.empty();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.empty();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.empty();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.empty();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void clonedDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
    }
    @IsTest
    static void clonedHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
                Account a = Chg.cloned();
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
    }
    @IsTest
    static void clonedGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.cloned();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.cloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.cloned();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.cloned();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void clonedShallowDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
    }
    @IsTest
    static void clonedShallowHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
                Account a = Chg.clonedShallow();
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
    }
    @IsTest
    static void clonedShallowGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.clonedShallow();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.clonedShallow();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.clonedShallow();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.clonedShallow();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void deepClonedDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
    }
    @IsTest
    static void deepClonedHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
                Account a = Chg.deepCloned();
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
    }
    @IsTest
    static void deepClonedGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.deepCloned();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.deepCloned();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.deepCloned();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.deepCloned();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void fromJsonDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
    }
    @IsTest
    static void fromJsonHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
                Account a = Chg.fromJson();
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
    }
    @IsTest
    static void fromJsonGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.fromJson();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.fromJson();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.fromJson();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.fromJson();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void fromTextDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
    }
    @IsTest
    static void fromTextHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
                Account a = Chg.fromText();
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
    }
    @IsTest
    static void fromTextGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0] = Chg.x();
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').set(0, Chg.x());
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').add(Chg.x());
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').add(0, Chg.x());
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
                Account a = Chg.fromText();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Contacts').remove(0) });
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').clear();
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').sort();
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts').addAll(new List<SObject>{ Chg.x() });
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0] = null;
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0] = a.getSObjects('Contacts')[2];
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', 'x');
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
                Account a = Chg.fromText();
                try {
                    a.getSObjects('Contacts')[0].put('LastName', a.getSObjects('Contacts')[0].get('LastName') + 'x');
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
                Account a = Chg.fromText();
                try {
                    for (SObject c : a.getSObjects('Contacts')) {
                        c.put('LastName', c.get('LastName') + '!');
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
                Account a = Chg.fromText();
                try {
                    r = (a.getSObjects('Contacts') === a.getSObjects('Contacts')) + ' ' + (a.getSObjects('Contacts')[0] === a.getSObjects('Contacts')[0]);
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
    }
    @IsTest
    static void notQueriedDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
    }
    @IsTest
    static void notQueriedHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
                Account a = Chg.notQueried();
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
    }
    @IsTest
    static void madeDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
    }
    @IsTest
    static void madeHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
                Account a = Chg.made();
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
    }
    @IsTest
    static void customDirect() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0] = new ChgKid__c(Name = 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.set(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.add(new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.add(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    r = Chg.names(new List<SObject>{ a.Kids__r.remove(0) });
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.clear();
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.sort();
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r.addAll(new List<ChgKid__c>{ new ChgKid__c(Name = 'x') });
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0] = null;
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0] = a.Kids__r[2];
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0].Name = 'x';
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0].put('Name', 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.Kids__r[0].Name += 'x';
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
                ChgTop__c a = Chg.customQueried();
                try {
                    for (ChgKid__c c : a.Kids__r) {
                        c.Name += '!';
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
                ChgTop__c a = Chg.customQueried();
                try {
                    r = (a.Kids__r === a.Kids__r) + ' ' + (a.Kids__r[0] === a.Kids__r[0]);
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
    }
    @IsTest
    static void customHeld() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held[0] = new ChgKid__c(Name = 'x');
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held.set(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held.add(new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held.add(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held.addAll(new List<ChgKid__c>{ new ChgKid__c(Name = 'x') });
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held[0].Name = 'x';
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held[0].put('Name', 'x');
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    held[0].Name += 'x';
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
                try {
                    for (ChgKid__c c : held) {
                        c.Name += '!';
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
                ChgTop__c a = Chg.customQueried();
                List<ChgKid__c> held = a.Kids__r;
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
    }
    @IsTest
    static void customGets() {
        String rows = 'ROWS';
        {
            String r = 'done';
            try {
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0] = new ChgKid__c(Name = 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').set(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').add(new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').add(0, new ChgKid__c(Name = 'x'));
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
                ChgTop__c a = Chg.customQueried();
                try {
                    r = Chg.names(new List<SObject>{ a.getSObjects('Kids__r').remove(0) });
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').clear();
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').sort();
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r').addAll(new List<SObject>{ new ChgKid__c(Name = 'x') });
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0] = null;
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0] = a.getSObjects('Kids__r')[2];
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0].put('Name', 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0].put('Name', 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    a.getSObjects('Kids__r')[0].put('Name', a.getSObjects('Kids__r')[0].get('Name') + 'x');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    for (SObject c : a.getSObjects('Kids__r')) {
                        c.put('Name', c.get('Name') + '!');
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
                ChgTop__c a = Chg.customQueried();
                try {
                    r = (a.getSObjects('Kids__r') === a.getSObjects('Kids__r')) + ' ' + (a.getSObjects('Kids__r')[0] === a.getSObjects('Kids__r')[0]);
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
    }
}
