public class TsgStat {
  public static String lone;
  public static String lit = 'S';
  public static Integer cnt = 10;
  public static Account rec;
  public static List<String> items = new List<String>{ 'S' };
  public static Map<String, String> bag = new Map<String, String>{ 'k' => 'S' };
  public static String key = 'no such name';
  public static String auto { get; set; }
  public static String calc { get { return 'g:' + lone; } set { lone = value + '/' + lit; } }
  public static String getLone() { return 'lone=' + lone; }
  public static String getBare() { return lone; }
  public static String getLit() { return 'lit=' + lit; }
  public static String getLitOther() { return 'lit=' + LIT; }
  public static String getCnt() { return 'cnt=' + cnt; }
  public static String getAuto() { return 'auto=' + auto; }
  public static String isNull() { return lone == null ? 'null' : 'set'; }
  public static String write() { lone = 'W'; lit += 'w'; cnt++; cnt += 5; return lone + lit + cnt; }
  public static String readLater() { return lone + lit + cnt; }
  public static String recName() { return rec == null ? 'norec' : 'rec:' + rec.Name; }
  public static String recPath() { try { return 'name:' + rec.Name; } catch (NullPointerException err) { return 'NPE'; } }
  public static String listAll() { return items.size() + items[0] + items.get(0) + items; }
  public static String mapAll() { return bag.size() + bag.get('k') + bag; }
  public static String listAdd() { items.add('A'); return '' + items; }
  public static String param(String val) { return 'p=' + VAL + val; }
  public static String own() { String tmp = 'c'; tmp += 'd'; return 't=' + TMP + tmp; }
  public static String bind() { return 'n=' + [SELECT COUNT() FROM User WHERE Name = :key]; }
  public static String bindDyn() { return 'n=' + Database.countQuery('SELECT COUNT() FROM User WHERE Name = :key'); }
  public static String bindOnly() { try { return 'n=' + Database.countQuery('SELECT COUNT() FROM User WHERE Name = :onlyCaller'); } catch (Exception err) { return err.getTypeName() + ':' + err.getMessage(); } }
  public static String deep() { return TsgDeep.get() + '|' + getLone(); }
  public static String trg() { return '' + Trigger.new.size() + trigger.ISINSERT + Trigger.isExecuting + Trigger.new[0].get('Name') + (Trigger.old == null) + Trigger.operationType; }
  public static void trgWrite() { Trigger.new[0].put('Site', 'site'); for (SObject row : Trigger.new) { row.put('Sic', 'sic'); } }
  public class Nest {
    public String lit = 'J';
    public String outer() { return 'o=' + lone + cnt; }
    public String mine() { return 'm=' + lit; }
  }
}
