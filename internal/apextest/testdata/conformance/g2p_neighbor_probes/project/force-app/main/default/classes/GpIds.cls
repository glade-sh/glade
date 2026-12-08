public class GpIds {
 static Map<String, Object> o = new Map<String, Object>();
 static void put(String k, Id got, Object res) {
  String js = JSON.serialize(res);
  Object j = null;
  try { j = ((Map<String, Object>) JSON.deserializeUntyped(js)).get('id'); } catch (Exception e) { j = e.getTypeName(); }
  o.put(k, (got == null ? 'null' : String.valueOf(String.valueOf(got).length())) + '/' + (j instanceof String ? String.valueOf(((String) j).length()) : String.valueOf(j)));
 }
 static void fail(String k, Exception e) { o.put(k, e.getTypeName()); }
 public static String dml() {
  Account a = new Account(Name = 'g2p'); insert a;
  String s = String.valueOf(a.Id).substring(0, 15);
  Id i = (Id) s;
  try { Database.SaveResult r = Database.update(new Account(Id = i, Name = 'h'), false); put('update', r.getId(), r); } catch (Exception e) { fail('update', e); }
  try { Database.DeleteResult r = Database.delete(i, false); put('delete', r.getId(), r); } catch (Exception e) { fail('delete', e); }
  try { Database.UndeleteResult r = Database.undelete(i, false); put('undelete', r.getId(), r); } catch (Exception e) { fail('undelete', e); }
  try { Database.delete(i, false); Database.EmptyRecycleBinResult r = Database.emptyRecycleBin(new Account(Id = i)); put('emptyRecycleBin', r.getId(), r); } catch (Exception e) { fail('emptyRecycleBin', e); }
  return JSON.serialize(o);
 }
 public static String inserted() {
  Database.SaveResult r = Database.insert(new Account(Name = 'g2p'), false);
  put('insert', r.getId(), r);
  return JSON.serialize(o);
 }
 public static String nested() {
  Account a = new Account(Name = 'g2p'); insert a;
  Contact c = new Contact(LastName = 'g2p', AccountId = a.Id); insert c;
  Id i = (Id) String.valueOf(a.Id).substring(0, 15);
  Id k = (Id) String.valueOf(c.Id).substring(0, 15);
  Database.SaveResult r = Database.update(new List<Account>{new Account(Id = i, Name = 'h')}, false)[0];
  put('list', r.getId(), r);
  Map<String, Object> m = (Map<String, Object>) JSON.deserializeUntyped(JSON.serialize(new Map<String, Object>{'r' => r}));
  o.put('inMap', String.valueOf(((String) ((Map<String, Object>) m.get('r')).get('id')).length()));
  Database.SaveResult s = Database.update(new Contact(Id = k, AccountId = i), false);
  put('child', s.getId(), s);
  return JSON.serialize(o);
 }
 public static String locks() {
  Account a = new Account(Name = 'g2p'); insert a;
  Id i = (Id) String.valueOf(a.Id).substring(0, 15);
  try { Approval.LockResult r = Approval.lock(i, false); put('lock', r.getId(), r); } catch (Exception e) { fail('lock', e); }
  try { Approval.UnlockResult r = Approval.unlock(i, false); put('unlock', r.getId(), r); } catch (Exception e) { fail('unlock', e); }
  return JSON.serialize(o);
 }
 public static String typed() {
  String id18 = String.valueOf(UserInfo.getUserId());
  for (Integer n : new List<Integer>{15, 18}) {
   String b = '{"success":true,"errors":[],"id":"' + id18.substring(0, n) + '"}';
   try { Database.SaveResult r = (Database.SaveResult) JSON.deserialize(b, Database.SaveResult.class); put('save' + n, r.getId(), r); } catch (Exception e) { fail('save' + n, e); }
   try { Database.DeleteResult r = (Database.DeleteResult) JSON.deserialize(b, Database.DeleteResult.class); put('delete' + n, r.getId(), r); } catch (Exception e) { fail('delete' + n, e); }
   try { Database.UndeleteResult r = (Database.UndeleteResult) JSON.deserialize(b, Database.UndeleteResult.class); put('undelete' + n, r.getId(), r); } catch (Exception e) { fail('undelete' + n, e); }
   try { Approval.LockResult r = (Approval.LockResult) JSON.deserialize(b, Approval.LockResult.class); put('lock' + n, r.getId(), r); } catch (Exception e) { fail('lock' + n, e); }
   try { Approval.UnlockResult r = (Approval.UnlockResult) JSON.deserialize(b, Approval.UnlockResult.class); put('unlock' + n, r.getId(), r); } catch (Exception e) { fail('unlock' + n, e); }
  }
  return JSON.serialize(o);
 }
}