String out = '';
String lone = 'L'; String lit = 'M'; Integer rank = 9; List<TsgSub> subs = new List<TsgSub>{ new TsgSub(1), new TsgSub(2) }; subs.sort(); out = subs[0].rank + '|' + subs[0].sub() + '|' + String.valueOf(new TsgInst()) + '|' + lone + lit + rank;
System.debug(out);
