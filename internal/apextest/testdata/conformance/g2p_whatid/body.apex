List<String> cd = new List<String>();
for (Schema.SObjectType target : ContactRequest.WhatId.getDescribe().getReferenceTo()) cd.add(String.valueOf(target));
List<String> cm = new List<String>();
for (Schema.SObjectType target : ContactRequest.SObjectType.getDescribe().fields.getMap().get('WhatId').getDescribe().getReferenceTo()) cm.add(String.valueOf(target));
Map<String,Schema.SObjectField> fields = ContactRequest.SObjectType.getDescribe().fields.getMap();
String observation = String.join(new List<String>{'-','-',String.join(cd, ','),String.join(cm, ','),String.valueOf(fields.containsKey('WhatId')),String.valueOf(fields.containsKey('G2PGhostTarget__c'))}, '|');
