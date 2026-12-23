public class HeapCallbackHolder {
    public HeapErrException err = new HeapErrException('x');
    public List<HeapKey> keys = new List<HeapKey>();
    public Map<HeapKey, String> byKey = new Map<HeapKey, String>();
    public Set<HeapKey> keySet = new Set<HeapKey>();
    public Account acct = new Account(Name = 'cb');
    public static HeapErrException serr = new HeapErrException('s');
    public void exc(Integer i) {
        err.setMessage(HeapHolder.mid(i).repeat(1 + Math.mod(i, 6)));
        serr.setMessage(HeapHolder.mid(i).repeat(2 + Math.mod(i, 6)));
        String m = err.getMessage() + serr.getMessage();
        HeapErrException wrapped = new HeapErrException(m, err);
        String t = wrapped.getTypeName() + wrapped.getStackTraceString() + wrapped.getCause().getMessage().length();
        if (Math.mod(i, 9) == 8) { serr = new HeapErrException(t); }
    }
    public void sorting(Integer i) {
        keys.add(new HeapKey(HeapHolder.mid(40 - Math.mod(i * 7, 40))));
        keys.sort();
    }
    public void hashing(Integer i) {
        HeapKey k = new HeapKey(HeapHolder.mid(Math.mod(i, 9)));
        byKey.put(k, HeapHolder.mid(i));
        keySet.add(k);
        Boolean has = byKey.containsKey(new HeapKey(HeapHolder.mid(Math.mod(i, 5)))) && keySet.contains(k);
        List<HeapKey> copy = new List<HeapKey>(keySet);
        copy.sort();
        keys.addAll(copy);
    }
    public void sobjectNative(Integer i) {
        Account c = acct.clone(false, true, false, false);
        acct.Description = HeapHolder.mid(i).repeat(1 + Math.mod(i, 4));
        Map<String, Object> populated = acct.getPopulatedFieldsAsMap();
        acct.addError('e' + i);
        acct.put('Site', String.valueOf(populated.size()) + c.Name);
        acct.Parent = new Account(Name = HeapHolder.mid(i));
        acct.getSObject('Parent').put('Description', HeapHolder.mid(i).repeat(3));
    }
}
