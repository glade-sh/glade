// Anonymous describe membership. HEAD: true from API 55. Merge base: false before API 59.
Map<String, Schema.SObjectField> fields = Schema.getGlobalDescribe().get('workcapacityusage').getDescribe().fields.getMap();
System.debug('OBS ' + fields.containsKey('serviceterritoryid'));
