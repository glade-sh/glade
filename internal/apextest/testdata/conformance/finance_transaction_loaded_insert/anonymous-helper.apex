String outcome = LoadedDefaultWithoutWriter.insertLoaded('FinanceTransaction', 1);
System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|CreationMode', outcome);
