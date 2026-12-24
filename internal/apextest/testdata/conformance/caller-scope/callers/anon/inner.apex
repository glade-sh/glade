String out = '';
String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgStat.Nest box = new TsgStat.Nest(); out = box.outer() + '|' + box.mine() + '|' + lone + lit + cnt;
System.debug(out);
