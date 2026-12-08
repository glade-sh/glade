List<String> answers = new List<String>();
try { List<Lead> rows = [SELECT Id FROM Lead WHERE LastTransferDate = null LIMIT 1]; answers.add('query=ok'); } catch (Exception e) { answers.add('query=' + e.getTypeName() + ': ' + e.getMessage()); }
System.assert(false, 'G4OBS ' + String.join(answers, ' | '));
