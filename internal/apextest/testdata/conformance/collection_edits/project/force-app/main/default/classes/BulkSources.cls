public class BulkSources {
    public static String numbers() {
        List<String> out = new List<String>();
        for (Map<String,Object> part : new List<Map<String,Object>>{
            new Map<String,Object>(), new Map<String,Object>{'a'=>null}, new Map<String,Object>{'a'=>1},
            new Map<String,Object>{'a'=>1,'b'=>2}, new Map<String,Object>{'a'=>1,'b'=>null},
            new Map<String,Integer>{'a'=>1,'b'=>2} }) {
            Map<String,Integer> nums = new Map<String,Integer>{'c'=>0};
            Map<String,Object> wide = nums;
            String s = 'ok';
            try { wide.putAll(part); } catch (Exception ex) { s = ex.getTypeName() + ':' + ex.getMessage(); }
            out.add(s + '/' + wide.size() + '/' + nums.size());
        }
        return String.join(out,' ');
    }
    public static String others() {
        List<String> out = new List<String>();
        Map<String,Object> text = new Map<String,String>();
        try { text.putAll(new Map<String,Object>{'a'=>'s'}); out.add('ok'); }
        catch (Exception ex) { out.add(ex.getTypeName() + ':' + ex.getMessage()); }
        Map<String,Object> records = new Map<String,Account>();
        try { records.putAll(new Map<String,Object>{'a'=>new Account(),'b'=>null}); out.add('ok'); }
        catch (Exception ex) { out.add(ex.getTypeName() + ':' + ex.getMessage()); }
        Map<String,SObject> named = new Map<String,Account>();
        try { named.putAll(new Map<String,SObject>()); out.add('ok'); }
        catch (Exception ex) { out.add(ex.getTypeName() + ':' + ex.getMessage()); }
        List<SObject> rows = new List<Account>();
        try { rows.addAll(new List<SObject>{new Account(),new Contact()}); out.add('rows=' + rows.size()); }
        catch (Exception ex) { out.add(ex.getTypeName() + ':' + ex.getMessage()); }
        return String.join(out,' ');
    }
    public static String badIds() {
        List<String> out = new List<String>();
        for (Map<String,String> source : new List<Map<String,String>>{
            new Map<String,String>{'a'=>'bad'}, new Map<String,String>{'a'=>null,'b'=>'bad'} }) {
            Map<String,Id> m = new Map<String,Id>();
            Map<String,String> text = m;
            try {
                text.putAll(source);
                out.add('size=' + m.size() + ' value=' + text.get('a') + '/' + text.get('b'));
            } catch (Exception ex) { out.add(ex.getTypeName() + ':' + ex.getMessage() + ' size=' + m.size()); }
        }
        return String.join(out,' ');
    }
}
