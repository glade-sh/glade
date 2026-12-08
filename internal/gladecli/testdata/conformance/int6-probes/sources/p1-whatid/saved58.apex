Integer activityCountBefore = [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event];
System.debug(LoggingLevel.ERROR, 'INT6|whatid|' + JSON.serialize(new List<List<Boolean>>{NRvWhatId58.inspect(),NRvWhatId59.inspect()}));
System.assertEquals({residue}, [SELECT COUNT() FROM Task] + [SELECT COUNT() FROM Event] - activityCountBefore, 'Task and Event row-count delta');
