trigger RuParRun on RuPar__c (before update) { List<String> l = new List<String>(); for (RuPar__c p : Trigger.new) l.add(p.Note__c); RuState.log.add('P=' + String.join(l, ' ')); }
