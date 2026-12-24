String out = '';
String auto = 'L'; out = TsgStat.getAuto() + '|' + TsgStat.auto; TsgStat.auto = 'P'; out += '|' + TsgStat.getAuto() + '|' + auto;
System.debug(out);
