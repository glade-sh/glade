trigger TsgAccount on Account (before insert) {
  for (Account acc : Trigger.new) {
    String out = '';
    if (acc.Name == 'staticNull') {
      String lone = 'L'; out = TsgStat.getLone() + '|' + TsgStat.getBare() + '|' + TsgStat.isNull() + '|' + lone;
    }
    if (acc.Name == 'staticLit') {
      String lit = 'L'; out = TsgStat.getLit() + '|' + TsgStat.getLitOther() + '|' + lit;
    }
    if (acc.Name == 'otherCase') {
      String LONE = 'L'; String LIT = 'M'; out = TsgStat.getLone() + '|' + TsgStat.getLit() + '|' + lone;
    }
    if (acc.Name == 'forEach') {
      for (String lone : new List<String>{ 'L' }) { out = TsgStat.getLone() + '|' + lone; }
    }
    if (acc.Name == 'forCount') {
      for (Integer cnt = 1; cnt < 3; cnt++) { out += TsgStat.getCnt() + '|' + cnt + ';'; }
    }
    if (acc.Name == 'record') {
      Account rec = new Account(Name = 'callers'); out = TsgStat.recName() + '|' + TsgStat.recPath() + '|' + rec.Name;
    }
    if (acc.Name == 'listVar') {
      List<String> items = new List<String>{ 'L', 'M' }; out = TsgStat.listAll() + '|' + TsgStat.listAdd() + '|' + items;
    }
    if (acc.Name == 'mapVar') {
      Map<String, String> bag = new Map<String, String>{ 'k' => 'L', 'm' => 'M' }; out = TsgStat.mapAll() + '|' + bag.size();
    }
    if (acc.Name == 'autoProp') {
      String auto = 'L'; out = TsgStat.getAuto() + '|' + TsgStat.auto; TsgStat.auto = 'P'; out += '|' + TsgStat.getAuto() + '|' + auto;
    }
    if (acc.Name == 'calcProp') {
      String lone = 'L'; String lit = 'M'; out = TsgStat.calc; TsgStat.calc = 'P'; out += '|' + TsgStat.calc + '|' + TsgStat.lone + '|' + lone + lit;
    }
    if (acc.Name == 'param') {
      String val = 'L'; out = TsgStat.param('a') + '|' + val;
    }
    if (acc.Name == 'ownLocal') {
      String tmp = 'L'; out = TsgStat.own() + '|' + tmp;
    }
    if (acc.Name == 'write') {
      String lone = 'L'; String lit = 'M'; Integer cnt = 1; out = TsgStat.write() + '|' + TsgStat.readLater() + '|' + lone + lit + cnt;
    }
    if (acc.Name == 'bind') {
      String key = UserInfo.getName(); out = TsgStat.bind() + '|' + (key == null);
    }
    if (acc.Name == 'bindDyn') {
      String key = UserInfo.getName(); out = TsgStat.bindDyn() + '|' + (key == null);
    }
    if (acc.Name == 'bindOnly') {
      String onlyCaller = UserInfo.getName(); out = TsgStat.bindOnly() + '|' + (onlyCaller == null);
    }
    if (acc.Name == 'deep') {
      String lone = 'L'; String lit = 'M'; out = TsgStat.deep() + '|' + lone + lit;
    }
    if (acc.Name == 'inner') {
      String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgStat.Nest box = new TsgStat.Nest(); out = box.outer() + '|' + box.mine() + '|' + lone + lit + cnt;
    }
    if (acc.Name == 'staticInit') {
      String lone = 'L'; String seen = 'M'; String copy = 'N'; out = TsgInit.all() + '|' + lone + seen + copy;
    }
    if (acc.Name == 'instance') {
      String lone = 'L'; String lit = 'M'; Integer cnt = 1; String copy = 'N'; String block = 'O'; String ctor = 'P'; out = new TsgInst().all() + '|' + new TsgInst('a').all() + '|' + lone + lit + cnt + copy + block + ctor;
    }
    if (acc.Name == 'instProp') {
      String lone = 'L'; String lit = 'M'; String auto = 'N'; TsgInst box = new TsgInst(); out = box.getAuto() + '|' + box.calc; box.auto = 'A'; box.calc = 'C'; out += '|' + box.getAuto() + '|' + box.calc + '|' + lone + lit + auto;
    }
    if (acc.Name == 'instWrite') {
      String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgInst box = new TsgInst(); out = box.write() + '|' + box.all() + '|' + lone + lit + cnt;
    }
    if (acc.Name == 'callback') {
      String lone = 'L'; String lit = 'M'; Integer rank = 9; List<TsgSub> subs = new List<TsgSub>{ new TsgSub(1), new TsgSub(2) }; subs.sort(); out = subs[0].rank + '|' + subs[0].sub() + '|' + String.valueOf(new TsgInst()) + '|' + lone + lit + rank;
    }
    if (acc.Name == 'typeName') {
      String tsgOther = 'L'; out = TsgUse.go() + '|' + tsgOther;
    }
    if (acc.Name == 'context') {
      String size = 'L'; out = TsgStat.trg(); TsgStat.trgWrite(); out += '|' + Trigger.new[0].Site + '|' + acc.Sic;
    }
    if (acc.Name == 'nested') {
      String lone = 'L'; String lit = 'M'; Lead led = new Lead(LastName = 'nested', Company = 'c'); insert led; out = [SELECT Description FROM Lead WHERE Id = :led.Id].Description + '|' + lone + lit;
    }
    acc.Description = out;
  }
}
