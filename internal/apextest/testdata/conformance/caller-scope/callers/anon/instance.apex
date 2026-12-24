String out = '';
String lone = 'L'; String lit = 'M'; Integer cnt = 1; String copy = 'N'; String block = 'O'; String ctor = 'P'; out = new TsgInst().all() + '|' + new TsgInst('a').all() + '|' + lone + lit + cnt + copy + block + ctor;
System.debug(out);
