String idShape;
try {
    Id i = (Id) Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')[0].get('Id');
    idShape = String.valueOf(i.getSObjectType()) + '|' + String.valueOf(i).left(3) + '|' + String.valueOf(i).length();
} catch (Exception e) { idShape = e.getTypeName(); }
String lit;
try { lit = String.valueOf(Id.valueOf('1z9000000000001').getSObjectType()); } catch (Exception e) { lit = e.getTypeName(); }
List<String> c = new List<String>();
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView')); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null')); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView LIMIT 1')); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView', AccessLevel.SYSTEM_MODE)); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView', AccessLevel.USER_MODE)); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH USER_MODE')); } catch (Exception e) { c.add(e.getTypeName()); }
try { c.add('count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WITH SYSTEM_MODE')); } catch (Exception e) { c.add(e.getTypeName()); }
System.debug('OBS ' + idShape + ';' + lit + ';' + String.join(c, ','));
