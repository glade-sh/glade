Map<String, Schema.SObjectType> gd = Schema.getGlobalDescribe();
Integer keys = 0, vals = 0;
for (String k : gd.keySet()) if (k.toLowerCase().endsWith('changeevent')) keys++;
for (Schema.SObjectType t : gd.values()) if (t.getDescribe().getName().toLowerCase().endsWith('changeevent')) vals++;
System.debug('OBS|' + keys + '|' + vals + '|' + gd.size() + '|' +
    gd.containsKey('WorkPlanChangeEvent') + '|' + (gd.get('WorkPlanChangeEvent') != null) + '|' +
    gd.containsKey('AccountChangeEvent') + '|' + (gd.get('AccountChangeEvent') != null));
