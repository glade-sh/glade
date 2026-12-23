String idShape;
try {
    Id i = (Id) Database.query('SELECT Id FROM OutboundEngagementTmplView LIMIT 1')[0].get('Id');
    idShape = String.valueOf(i.getSObjectType()) + '|' + String.valueOf(i).left(3) + '|' + String.valueOf(i).length();
} catch (Exception e) {
    idShape = e.getTypeName();
}
String c1;
try { c1 = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView WHERE Id != null'); } catch (Exception e) { c1 = e.getTypeName(); }
String c2;
try { c2 = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView LIMIT 1'); } catch (Exception e) { c2 = e.getTypeName(); }
String c3;
try { c3 = 'count:' + Database.countQuery('SELECT COUNT() FROM OutboundEngagementTmplView', AccessLevel.SYSTEM_MODE); } catch (Exception e) { c3 = e.getTypeName(); }
System.debug('OBS ' + idShape + ';' + c1 + ',' + c2 + ',' + c3);
