String out = '';
Map<String, String> bag = new Map<String, String>{ 'k' => 'L', 'm' => 'M' }; out = TsgStat.mapAll() + '|' + bag.size();
System.debug(out);
