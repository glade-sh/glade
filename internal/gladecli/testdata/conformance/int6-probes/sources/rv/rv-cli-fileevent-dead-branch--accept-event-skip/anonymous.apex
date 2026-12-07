System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-fileevent-dead-branch|before');
Integer count = NprvFileWrapper.invoke(false);
System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-fileevent-dead-branch|after|' + count);
