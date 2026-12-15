public class GpSoq {
  public static Account pa, pb, other;
  public static Opportunity da, db;
  public static void seed() {
    pa = new Account(Name = 'gp a'); pb = new Account(Name = 'gp b'); other = new Account(Name = 'gp o'); insert new List<Account>{pa, pb, other};
    da = new Opportunity(Name = 'gp da', AccountId = pa.Id, StageName = 'Prospecting', CloseDate = Date.today());
    db = new Opportunity(Name = 'gp db', AccountId = pb.Id, StageName = 'Prospecting', CloseDate = Date.today());
    insert new List<Opportunity>{da, db};
  }
  static String rel(Id v, Id parent) { return v == null ? 'null' : (v == parent ? 'parent' : (v == other.Id ? 'other' : 'unrelated')); }
  // for each returned account row: population of the implicit AccountId on every child, then a stale save
  public static String obs(List<Account> rows) {
    List<Opportunity> kids = new List<Opportunity>(); Map<Id,Id> parentOf = new Map<Id,Id>(); String s = 'n=' + rows.size();
    for (Account a : rows) {
      if (a.Id != pa.Id && a.Id != pb.Id) { continue; }
      for (Opportunity o : a.Opportunities) {
        String f;
        try { f = rel(o.AccountId, a.Id); } catch (Exception e) { f = e.getTypeName(); }
        s += ' [' + (a.Id == pa.Id ? 'A' : 'B') + ':' + f + '/map=' + o.getPopulatedFieldsAsMap().containsKey('AccountId') + ']';
        kids.add(o); parentOf.put(o.Id, a.Id);
      }
    }
    for (Opportunity o : kids) { update new Opportunity(Id = o.Id, AccountId = other.Id); o.Name = 'Saved'; }
    try { update kids; } catch (Exception e) { return s + ' save=' + e.getTypeName(); }
    for (Opportunity o : [SELECT Id, AccountId FROM Opportunity WHERE Id IN :parentOf.keySet()]) { s += ' save:' + (o.Id == da.Id ? 'A' : 'B') + '=' + (o.AccountId == parentOf.get(o.Id) ? 'original' : 'other'); }
    return s;
  }
  // omitted AccountId: isSet, previous value returned by put, string form
  public static String omitted(List<Account> rows) {
    String s = '';
    for (Account a : rows) { if (a.Id != pa.Id) { continue; } for (Opportunity o : a.Opportunities) {
      s += 'isSet=' + o.isSet('AccountId');
      try { Object prev = o.put('AccountId', other.Id); s += ' prev=' + (prev == null ? 'null' : (prev == pa.Id ? 'parent' : 'other')); } catch (Exception e) { s += ' put=' + e.getTypeName(); }
      s += ' str=' + Gp.mask(String.valueOf(o)).replaceAll('Name=[^,}]*', 'Name=N');
    } }
    return s;
  }
}
