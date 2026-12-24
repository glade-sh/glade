String out = '';
Account rec = new Account(Name = 'callers'); out = TsgStat.recName() + '|' + TsgStat.recPath() + '|' + rec.Name;
System.debug(out);
