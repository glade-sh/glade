System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-publish-precedence|before');
NprvPublishWrapper.invoke(false);
Long millis = NprvBroken.invoke();
System.debug(LoggingLevel.ERROR, 'INT6|rv-cli-publish-precedence|after|' + (millis > 0));
