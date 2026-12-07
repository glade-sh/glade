trigger Int6SoqlCompileTrigger on Account (before insert) {
System.debug(LoggingLevel.ERROR, 'INT6|root-and-child|compiled|' + String.valueOf([SELECT FIELDS(STANDARD),
 (SELECT FIELDS(ALL) FROM Contacts LIMIT 1) FROM Account LIMIT 1]));
}