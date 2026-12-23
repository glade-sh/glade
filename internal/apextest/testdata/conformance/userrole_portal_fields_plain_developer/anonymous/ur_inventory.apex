List<String> names = new List<String>();
for (Schema.SObjectField f : Schema.SObjectType.UserRole.fields.getMap().values()) { names.add(f.getDescribe().getName()); }
names.sort();
System.debug('UR|inventory|' + String.join(names, ','));
