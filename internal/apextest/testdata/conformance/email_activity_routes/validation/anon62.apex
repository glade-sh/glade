Savepoint point=Database.setSavepoint();
System.debug('G3ROW|directlong|'+ EmailValidation62.observe(false,false));
System.debug('G3ROW|directcontact|'+ EmailValidation62.observe(false,true));
System.debug('G3ROW|triggerlong|'+ EmailValidation62.observe(true,false));
System.debug('G3ROW|triggercontact|'+ EmailValidation62.observe(true,true));
Database.rollback(point);
