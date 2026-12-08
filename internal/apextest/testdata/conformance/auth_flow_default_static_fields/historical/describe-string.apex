AuthProvider row = new AuthProvider();
Map<String, Schema.SObjectField> fieldMap = Schema.SObjectType.AuthProvider.fields.getMap();
List<String> answers = new List<String>();
answers.add('FlowDefaultAccountId-map=' + fieldMap.containsKey('FlowDefaultAccountId'));
try { Object value = row.get('FlowDefaultAccountId'); answers.add('FlowDefaultAccountId-get=ok'); } catch (Exception e) { answers.add('FlowDefaultAccountId-get=' + e.getTypeName() + ': ' + e.getMessage()); }
try { row.put('FlowDefaultAccountId', null); answers.add('FlowDefaultAccountId-put=ok'); } catch (Exception e) { answers.add('FlowDefaultAccountId-put=' + e.getTypeName() + ': ' + e.getMessage()); }
answers.add('FlowDefaultProfileId-map=' + fieldMap.containsKey('FlowDefaultProfileId'));
try { Object value = row.get('FlowDefaultProfileId'); answers.add('FlowDefaultProfileId-get=ok'); } catch (Exception e) { answers.add('FlowDefaultProfileId-get=' + e.getTypeName() + ': ' + e.getMessage()); }
try { row.put('FlowDefaultProfileId', null); answers.add('FlowDefaultProfileId-put=ok'); } catch (Exception e) { answers.add('FlowDefaultProfileId-put=' + e.getTypeName() + ': ' + e.getMessage()); }
System.assert(false, 'G4OBS ' + String.join(answers, ' | '));
