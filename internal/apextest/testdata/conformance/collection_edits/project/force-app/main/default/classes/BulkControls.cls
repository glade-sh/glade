public with sharing class BulkControls {
    private static List<Object> relay(List<Integer> source) { return source; }
    public static String lists() {
        List<String> log = new List<String>();
        for (List<Object> part : new List<List<Object>>{new List<Object>{2,3,4L},new List<Object>{4L,2,3},new List<Object>{2,3}}) {
            List<Integer> nums = new List<Integer>{1};
            List<Object> view = relay(nums);
            try { view.addAll(part); log.add('ok/' + nums + '/' + view); }
            catch (Exception ex) { log.add(ex.getTypeName() + ':' + ex.getMessage() + '/' + nums); }
        }
        return String.join(log,' ');
    }
    public static String maps() {
        List<String> log = new List<String>();
        Object o = new Map<String,Integer>{'x'=>1};
        Map<String,Object> m = (Map<String,Object>)o;
        try { m.putAll(new Map<String,Object>{'x'=>false}); log.add('ok'); }
        catch (Exception ex) { log.add(ex.getTypeName() + ':' + ex.getMessage() + '/' + m.get('x')); }
        Map<String,Object> words = new Map<String,String>();
        try { words.putAll(new Map<String,Object>{'a'=>true,'b'=>2L}); log.add('ok'); }
        catch (Exception ex) { log.add(ex.getTypeName() + ':' + ex.getMessage() + '/' + words.size()); }
        Map<String,Object> ints = new Map<String,Integer>();
        try { ints.putAll(new Map<String,Object>{'a'=>3,'b'=>null}); log.add('ok'); }
        catch (Exception ex) { log.add(ex.getTypeName() + ':' + ex.getMessage() + '/' + ints.size()); }
        Map<String,Integer> narrow = new Map<String,Integer>{'a'=>3,'b'=>null};
        Map<String,Object> more = narrow;
        ints.putAll(more);
        return String.join(log,' ') + ' narrow=' + ints.size();
    }
}
