Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
Schema.SObjectType policy = types.get('PrivacyPolicyDefinition');
System.assert(false, 'OBS|contains=' + types.containsKey('PrivacyPolicyDefinition') + '|present=' + (policy != null));
