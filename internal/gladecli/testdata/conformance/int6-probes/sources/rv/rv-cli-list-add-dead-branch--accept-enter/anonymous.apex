System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-list-add-dead-branch|before');
Integer count = NprvListWrapper.invoke(true);
System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-list-add-dead-branch|after|' + count);
