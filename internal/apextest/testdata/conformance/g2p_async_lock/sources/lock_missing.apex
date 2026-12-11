OBJECT record = new OBJECT(Id='PREFIX000000000001');
System.assertEquals(0, [SELECT COUNT() FROM OBJECT WHERE Id = :record.Id]);
Approval.lock(recordARGUMENT);
