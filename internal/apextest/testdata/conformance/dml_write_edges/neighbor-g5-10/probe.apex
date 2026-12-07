Id absentParent = '500000000000001AAA';
Database.SaveResult result = Database.insert(new Case(Subject='Juniper case', Status='New', Origin='Phone', ParentId=absentParent), false);
System.debug('G5=absent:' + (result.isSuccess() ? 'ok' : String.valueOf(result.getErrors()[0].getStatusCode()) + ':' + JSON.serialize(result.getErrors()[0].getFields()) + ':' + result.getErrors()[0].getMessage()));
