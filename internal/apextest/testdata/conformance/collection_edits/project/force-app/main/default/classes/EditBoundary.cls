public class EditBoundary {
    public static String keys() {
        Id k = UserInfo.getUserId();
        String full = String.valueOf(k), shorter = full.substring(0,15);
        Map<Object,Integer> m = new Map<Object,Integer>{ k => 1 };
        Map<Object,Object> wide = m;
        String out = 'short=' + wide.get(shorter) + '/' + wide.containsKey(shorter) + '/' + wide.remove(shorter);
        m.put(k,2);
        out += ' full=' + wide.put(full,3) + '/' + wide.size() + '/' + wide.remove(k);
        m.clear();
        m.put(shorter,4);
        out += ' id=' + wide.get(k) + '/' + wide.containsKey(k) + '/' + wide.remove(k);
        m.put(shorter,5);
        m.put(full,6);
        out += ' text=' + m.size() + '/' + wide.remove(k) + '/' + m.get(shorter) + '/' + m.get(full);
        m.clear();
        m.put('Ab',7);
        m.put(1,8);
        out += ' other=' + wide.remove('ab') + '/' + wide.remove(1L) + '/' + wide.size();
        return out;
    }
    public static String copyList() {
        List<String> out = new List<String>();
        for (List<Object> part : new List<List<Object>>{ new List<Object>{null,'x'}, new List<Object>{1,'x'}, new List<Object>{'x',1}, new List<Object>{1,'x',false} }) {
            List<Integer> nums = new List<Integer>();
            List<Object> wide = nums;
            String s = 'ok';
            try { wide.addAll(part); } catch (Exception ex) { s = ex.getTypeName(); }
            out.add(s + '/' + wide + '/' + nums.size());
        }
        List<String> texts = new List<String>();
        List<Object> wide = texts;
        try { wide.addAll(new List<Object>{'y',5}); out.add('text=' + wide); }
        catch (Exception ex) { out.add(ex.getTypeName() + '/' + wide); }
        List<Account> rows = new List<Account>();
        List<Object> views = rows;
        try { views.addAll(new List<Object>{new Account(),new Contact()}); out.add('rows=' + views.size()); }
        catch (Exception ex) { out.add(ex.getTypeName() + '/' + views.size()); }
        return String.join(out,' ');
    }
    public static String copyMap() {
        List<String> out = new List<String>();
        for (Map<String,Object> part : new List<Map<String,Object>>{
            new Map<String,Object>{'a'=>1,'b'=>'x'}, new Map<String,Object>{'a'=>'x','b'=>1},
            new Map<String,Object>{'a'=>null,'b'=>'x'}, new Map<String,Object>{'a'=>null,'b'=>1} }) {
            Map<String,Integer> nums = new Map<String,Integer>();
            Map<String,Object> wide = nums;
            String s = 'ok';
            try { wide.putAll(part); } catch (Exception ex) { s = ex.getTypeName(); }
            out.add(s + '/' + wide.size() + '/' + nums.size() + '/' + wide.get('a') + '/' + wide.get('b'));
        }
        return String.join(out,' ');
    }
    public static String fixed(String op) {
        try {
            insert new Account();
        } catch (DmlException ex) {
            List<String> f = ex.getDmlFieldNames(0);
            List<Object> view = f;
            if (op == 'set') { view.set(0,'New'); }
            if (op == 'addAll') { f.addAll(new List<String>{'X'}); }
            if (op == 'empty') { f.addAll(new List<String>()); }
            if (op == 'indexed') { f.add(0,'X'); }
            if (op == 'sort') { f.sort(); }
            if (op == 'bad') { f.remove(8); }
            return 'size=' + f.size() + ' stored=' + (f[0] == 'New') + ' read=' + (ex.getDmlFieldNames(0)[0] == 'New');
        }
        return 'no failure';
    }
}
