Savepoint fgDmlCaptureSavepoint = Database.setSavepoint();
EventLogFile row = new EventLogFile(LogDate=Datetime.newInstanceGMT(2026,1,1,0,0,0));
System.debug('OBSERVED|accepted');

Database.rollback(fgDmlCaptureSavepoint);
