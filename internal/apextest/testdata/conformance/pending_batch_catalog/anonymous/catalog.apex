Integer before = [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex'];
Id first = System.scheduleBatch(new CatalogBatch(), 'one', 20);
Integer after = [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex'];
Id second = System.scheduleBatch(new CatalogBatch(), 'two', 1, 2);
Integer scoped = [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex'];
Integer waiting = [SELECT COUNT() FROM CronTrigger WHERE Id IN :new Set<Id>{first, second} AND State='WAITING'];
Id direct = Database.executeBatch(new CatalogBatch());
Integer ready = [SELECT COUNT() FROM AsyncApexJob WHERE JobType='BatchApex'];
System.assert(false, 'ROWS\nfirst: ' + (after-before) + '\nsecond: ' + (scoped-before) +
    '\nwaiting: ' + waiting + '\ndirect: ' + (ready-scoped));
