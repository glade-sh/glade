@IsTest
private class N1Psf {
 static void probe(Integer part) {
  List<String> names = new List<String>();
  for (Schema.SObjectField field : Schema.getGlobalDescribe().get('permissionset').getDescribe().fields.getMap().values()) names.add(field.getDescribe().getName());
  names.sort();
  String o = 'OBS|' + names.size() + '|';
  for (Integer i = part * 160; i < names.size() && i < part * 160 + 160; i++) o += names[i].replace('Permissions', '~') + ',';
  System.assert(false, o + '|END');
 }
 @IsTest static void a() { probe(0); }
 @IsTest static void b() { probe(1); }
 @IsTest static void c() { probe(2); }
}
