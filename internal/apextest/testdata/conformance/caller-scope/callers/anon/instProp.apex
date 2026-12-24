String out = '';
String lone = 'L'; String lit = 'M'; String auto = 'N'; TsgInst box = new TsgInst(); out = box.getAuto() + '|' + box.calc; box.auto = 'A'; box.calc = 'C'; out += '|' + box.getAuto() + '|' + box.calc + '|' + lone + lit + auto;
System.debug(out);
