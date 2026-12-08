new HandledErrorBatch(false).execute(null, null);
Account captured = [SELECT Description FROM Account WHERE Name = 'Handled error heap probe'];
System.assert(false, 'HEAPROW|' + captured.Description);
