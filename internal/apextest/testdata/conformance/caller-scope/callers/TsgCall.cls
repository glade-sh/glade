public class TsgCall {
  public static String s_staticNull() {
    String out = '';
    String lone = 'L'; out = TsgStat.getLone() + '|' + TsgStat.getBare() + '|' + TsgStat.isNull() + '|' + lone;
    return out;
  }
  public String i_staticNull() {
    String out = '';
    String lone = 'L'; out = TsgStat.getLone() + '|' + TsgStat.getBare() + '|' + TsgStat.isNull() + '|' + lone;
    return out;
  }
  public static String s_staticLit() {
    String out = '';
    String lit = 'L'; out = TsgStat.getLit() + '|' + TsgStat.getLitOther() + '|' + lit;
    return out;
  }
  public String i_staticLit() {
    String out = '';
    String lit = 'L'; out = TsgStat.getLit() + '|' + TsgStat.getLitOther() + '|' + lit;
    return out;
  }
  public static String s_otherCase() {
    String out = '';
    String LONE = 'L'; String LIT = 'M'; out = TsgStat.getLone() + '|' + TsgStat.getLit() + '|' + lone;
    return out;
  }
  public String i_otherCase() {
    String out = '';
    String LONE = 'L'; String LIT = 'M'; out = TsgStat.getLone() + '|' + TsgStat.getLit() + '|' + lone;
    return out;
  }
  public static String s_forEach() {
    String out = '';
    for (String lone : new List<String>{ 'L' }) { out = TsgStat.getLone() + '|' + lone; }
    return out;
  }
  public String i_forEach() {
    String out = '';
    for (String lone : new List<String>{ 'L' }) { out = TsgStat.getLone() + '|' + lone; }
    return out;
  }
  public static String s_forCount() {
    String out = '';
    for (Integer cnt = 1; cnt < 3; cnt++) { out += TsgStat.getCnt() + '|' + cnt + ';'; }
    return out;
  }
  public String i_forCount() {
    String out = '';
    for (Integer cnt = 1; cnt < 3; cnt++) { out += TsgStat.getCnt() + '|' + cnt + ';'; }
    return out;
  }
  public static String s_record() {
    String out = '';
    Account rec = new Account(Name = 'callers'); out = TsgStat.recName() + '|' + TsgStat.recPath() + '|' + rec.Name;
    return out;
  }
  public String i_record() {
    String out = '';
    Account rec = new Account(Name = 'callers'); out = TsgStat.recName() + '|' + TsgStat.recPath() + '|' + rec.Name;
    return out;
  }
  public static String s_listVar() {
    String out = '';
    List<String> items = new List<String>{ 'L', 'M' }; out = TsgStat.listAll() + '|' + TsgStat.listAdd() + '|' + items;
    return out;
  }
  public String i_listVar() {
    String out = '';
    List<String> items = new List<String>{ 'L', 'M' }; out = TsgStat.listAll() + '|' + TsgStat.listAdd() + '|' + items;
    return out;
  }
  public static String s_mapVar() {
    String out = '';
    Map<String, String> bag = new Map<String, String>{ 'k' => 'L', 'm' => 'M' }; out = TsgStat.mapAll() + '|' + bag.size();
    return out;
  }
  public String i_mapVar() {
    String out = '';
    Map<String, String> bag = new Map<String, String>{ 'k' => 'L', 'm' => 'M' }; out = TsgStat.mapAll() + '|' + bag.size();
    return out;
  }
  public static String s_autoProp() {
    String out = '';
    String auto = 'L'; out = TsgStat.getAuto() + '|' + TsgStat.auto; TsgStat.auto = 'P'; out += '|' + TsgStat.getAuto() + '|' + auto;
    return out;
  }
  public String i_autoProp() {
    String out = '';
    String auto = 'L'; out = TsgStat.getAuto() + '|' + TsgStat.auto; TsgStat.auto = 'P'; out += '|' + TsgStat.getAuto() + '|' + auto;
    return out;
  }
  public static String s_calcProp() {
    String out = '';
    String lone = 'L'; String lit = 'M'; out = TsgStat.calc; TsgStat.calc = 'P'; out += '|' + TsgStat.calc + '|' + TsgStat.lone + '|' + lone + lit;
    return out;
  }
  public String i_calcProp() {
    String out = '';
    String lone = 'L'; String lit = 'M'; out = TsgStat.calc; TsgStat.calc = 'P'; out += '|' + TsgStat.calc + '|' + TsgStat.lone + '|' + lone + lit;
    return out;
  }
  public static String s_param() {
    String out = '';
    String val = 'L'; out = TsgStat.param('a') + '|' + val;
    return out;
  }
  public String i_param() {
    String out = '';
    String val = 'L'; out = TsgStat.param('a') + '|' + val;
    return out;
  }
  public static String s_ownLocal() {
    String out = '';
    String tmp = 'L'; out = TsgStat.own() + '|' + tmp;
    return out;
  }
  public String i_ownLocal() {
    String out = '';
    String tmp = 'L'; out = TsgStat.own() + '|' + tmp;
    return out;
  }
  public static String s_write() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; out = TsgStat.write() + '|' + TsgStat.readLater() + '|' + lone + lit + cnt;
    return out;
  }
  public String i_write() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; out = TsgStat.write() + '|' + TsgStat.readLater() + '|' + lone + lit + cnt;
    return out;
  }
  public static String s_bind() {
    String out = '';
    String key = UserInfo.getName(); out = TsgStat.bind() + '|' + (key == null);
    return out;
  }
  public String i_bind() {
    String out = '';
    String key = UserInfo.getName(); out = TsgStat.bind() + '|' + (key == null);
    return out;
  }
  public static String s_bindDyn() {
    String out = '';
    String key = UserInfo.getName(); out = TsgStat.bindDyn() + '|' + (key == null);
    return out;
  }
  public String i_bindDyn() {
    String out = '';
    String key = UserInfo.getName(); out = TsgStat.bindDyn() + '|' + (key == null);
    return out;
  }
  public static String s_bindOnly() {
    String out = '';
    String onlyCaller = UserInfo.getName(); out = TsgStat.bindOnly() + '|' + (onlyCaller == null);
    return out;
  }
  public String i_bindOnly() {
    String out = '';
    String onlyCaller = UserInfo.getName(); out = TsgStat.bindOnly() + '|' + (onlyCaller == null);
    return out;
  }
  public static String s_deep() {
    String out = '';
    String lone = 'L'; String lit = 'M'; out = TsgStat.deep() + '|' + lone + lit;
    return out;
  }
  public String i_deep() {
    String out = '';
    String lone = 'L'; String lit = 'M'; out = TsgStat.deep() + '|' + lone + lit;
    return out;
  }
  public static String s_inner() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgStat.Nest box = new TsgStat.Nest(); out = box.outer() + '|' + box.mine() + '|' + lone + lit + cnt;
    return out;
  }
  public String i_inner() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgStat.Nest box = new TsgStat.Nest(); out = box.outer() + '|' + box.mine() + '|' + lone + lit + cnt;
    return out;
  }
  public static String s_staticInit() {
    String out = '';
    String lone = 'L'; String seen = 'M'; String copy = 'N'; out = TsgInit.all() + '|' + lone + seen + copy;
    return out;
  }
  public String i_staticInit() {
    String out = '';
    String lone = 'L'; String seen = 'M'; String copy = 'N'; out = TsgInit.all() + '|' + lone + seen + copy;
    return out;
  }
  public static String s_instance() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; String copy = 'N'; String block = 'O'; String ctor = 'P'; out = new TsgInst().all() + '|' + new TsgInst('a').all() + '|' + lone + lit + cnt + copy + block + ctor;
    return out;
  }
  public String i_instance() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; String copy = 'N'; String block = 'O'; String ctor = 'P'; out = new TsgInst().all() + '|' + new TsgInst('a').all() + '|' + lone + lit + cnt + copy + block + ctor;
    return out;
  }
  public static String s_instProp() {
    String out = '';
    String lone = 'L'; String lit = 'M'; String auto = 'N'; TsgInst box = new TsgInst(); out = box.getAuto() + '|' + box.calc; box.auto = 'A'; box.calc = 'C'; out += '|' + box.getAuto() + '|' + box.calc + '|' + lone + lit + auto;
    return out;
  }
  public String i_instProp() {
    String out = '';
    String lone = 'L'; String lit = 'M'; String auto = 'N'; TsgInst box = new TsgInst(); out = box.getAuto() + '|' + box.calc; box.auto = 'A'; box.calc = 'C'; out += '|' + box.getAuto() + '|' + box.calc + '|' + lone + lit + auto;
    return out;
  }
  public static String s_instWrite() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgInst box = new TsgInst(); out = box.write() + '|' + box.all() + '|' + lone + lit + cnt;
    return out;
  }
  public String i_instWrite() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer cnt = 1; TsgInst box = new TsgInst(); out = box.write() + '|' + box.all() + '|' + lone + lit + cnt;
    return out;
  }
  public static String s_callback() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer rank = 9; List<TsgSub> subs = new List<TsgSub>{ new TsgSub(1), new TsgSub(2) }; subs.sort(); out = subs[0].rank + '|' + subs[0].sub() + '|' + String.valueOf(new TsgInst()) + '|' + lone + lit + rank;
    return out;
  }
  public String i_callback() {
    String out = '';
    String lone = 'L'; String lit = 'M'; Integer rank = 9; List<TsgSub> subs = new List<TsgSub>{ new TsgSub(1), new TsgSub(2) }; subs.sort(); out = subs[0].rank + '|' + subs[0].sub() + '|' + String.valueOf(new TsgInst()) + '|' + lone + lit + rank;
    return out;
  }
  public static String s_typeName() {
    String out = '';
    String tsgOther = 'L'; out = TsgUse.go() + '|' + tsgOther;
    return out;
  }
  public String i_typeName() {
    String out = '';
    String tsgOther = 'L'; out = TsgUse.go() + '|' + tsgOther;
    return out;
  }
}
