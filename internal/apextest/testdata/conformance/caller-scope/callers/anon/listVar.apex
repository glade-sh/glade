String out = '';
List<String> items = new List<String>{ 'L', 'M' }; out = TsgStat.listAll() + '|' + TsgStat.listAdd() + '|' + items;
System.debug(out);
