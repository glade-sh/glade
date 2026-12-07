public class Int6SoqlCompileSaved { public static void observe() {
System.debug(LoggingLevel.ERROR, 'INT6|valid-fields-valid-filter|compiled|' + String.valueOf([SELECT Id,
 (SELECT Id,
   (SELECT Id,
     (SELECT Id FROM Attachments)
    FROM Cases WHERE Id != null)
  FROM Contacts)
 FROM Account]));
} }