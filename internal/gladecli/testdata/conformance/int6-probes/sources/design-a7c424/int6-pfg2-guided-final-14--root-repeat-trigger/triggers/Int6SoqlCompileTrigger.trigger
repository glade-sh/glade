trigger Int6SoqlCompileTrigger on Account (before insert) {
System.debug(LoggingLevel.ERROR, 'INT6|root-repeat|compiled|' + String.valueOf([SELECT FIELDS(STANDARD),
 FIELDS(ALL) FROM Account LIMIT 1]));
}