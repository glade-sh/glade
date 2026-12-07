public class Int6SoqlCompileSaved { public static void observe() {
System.debug(LoggingLevel.ERROR, 'INT6|valid-fields-invalid-filter|compiled|' + String.valueOf([SELECT Id,
 (SELECT Id,
   (SELECT Id,
     (SELECT Id FROM Attachments)
    FROM Cases WHERE Int6NoSuchFilter__c = 'x')
  FROM Contacts)
 FROM Account]));
} }