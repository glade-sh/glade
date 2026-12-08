List<String> answers = new List<String>();
try { List<AuthProvider> rows = [SELECT FlowDefaultAccountId FROM AuthProvider LIMIT 1]; answers.add('select=ok'); } catch (Exception e) { answers.add('select=' + e.getTypeName() + ': ' + e.getMessage()); }
System.assert(false, 'G4OBS ' + String.join(answers, ' | '));
