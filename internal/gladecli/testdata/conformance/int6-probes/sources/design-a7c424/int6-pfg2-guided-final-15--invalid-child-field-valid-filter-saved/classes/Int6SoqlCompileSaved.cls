public class Int6SoqlCompileSaved { public static void observe() {
System.debug(LoggingLevel.ERROR, 'INT6|invalid-child-field-valid-filter|compiled|' + String.valueOf([SELECT Id,
 (SELECT Id,
   (SELECT Id, Int6NoSuchProjection__c,
     (SELECT Id FROM Attachments)
    FROM Cases WHERE Id != null)
  FROM Contacts)
 FROM Account]));
} }