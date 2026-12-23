Map<String, Schema.SObjectField> r = Schema.SObjectType.UserRole.fields.getMap(), u = Schema.SObjectType.User.fields.getMap();
List<String> o = new List<String>();
for (String f : new List<String>{'portalrole','portaltype','portalaccountid','portalaccountownerid'}) o.add('UserRole.' + f + '=' + r.containsKey(f));
for (String f : new List<String>{'portalrole','isportalenabled','isportalselfregistered','contactid','accountid'}) o.add('User.' + f + '=' + u.containsKey(f));
try { Database.query('SELECT PortalRole FROM UserRole LIMIT 1'); o.add('q=ok'); } catch (Exception e) { o.add('q=' + e.getMessage().replace('\n', '/').left(90)); }
throw new IllegalArgumentException('OBS|' + String.join(o, '|'));
