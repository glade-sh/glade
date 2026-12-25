String r;
SObject fresh = new Case();
try { List<SObject> l = fresh.getSObjects('AttachedContentNotes'); r = l == null ? 'null' : 'size ' + l.size(); } catch (Exception e) { r = e.getTypeName() + ': ' + e.getMessage(); }
System.debug('got ' + r);
