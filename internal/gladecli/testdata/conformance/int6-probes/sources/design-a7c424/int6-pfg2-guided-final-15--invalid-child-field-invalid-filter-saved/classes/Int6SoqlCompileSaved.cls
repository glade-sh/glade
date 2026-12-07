public class Int6SoqlCompileSaved { public static void observe() {
System.debug(LoggingLevel.ERROR, 'INT6|invalid-child-field-invalid-filter|compiled|' + String.valueOf([SELECT Id,
 (SELECT Id,
   (SELECT Id, Int6NoSuchProjection__c,
     (SELECT Id FROM Attachments)
    FROM Cases WHERE Int6NoSuchFilter__c = 'x')
  FROM Contacts)
 FROM Account]));
} }