List<String> answers = new List<String>();
try { List<Lead> rows = [SELECT LastTransferDate FROM Lead WITH SYSTEM_MODE LIMIT 1]; answers.add('query=ok'); } catch (Exception e) { answers.add('query=' + e.getTypeName() + ': ' + e.getMessage()); }
System.assert(false, 'G4OBS ' + String.join(answers, ' | '));
