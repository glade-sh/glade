public class WriteChanges {
    public static String through(Map<String,String> view, Map<String,Id> m, Integer mode) {
        String full = String.valueOf(UserInfo.getUserId());
        String s = '';
        try {
            if (mode == 0) { s = 'put=' + (view.put('a',full) == null); }
            if (mode == 1) { s = 'bad=' + (view.put('a','bad') == null); }
            if (mode == 2) { view.putAll(new Map<String,String>{'a'=>null,'b'=>'bad','c'=>full}); }
            if (mode == 3) { view.putAll(new Map<String,String>{'a'=>full,'b'=>full,'c'=>'bad'}); }
            if (mode == 4) { view.putAll(new Map<String,String>{'a'=>full,'b'=>null}); }
        } catch (Exception e) { s = e.getTypeName() + ':' + e.getMessage(); }
        return s + '/' + m.size() + '/' + view.size() + '/' + m.containsKey('a') + '/' + view.containsKey('b') + '/' + ((Object)view.get('a') instanceof Id);
    }
    public static String changes(Integer route) {
        List<String> answers = new List<String>();
        for (Integer n=0; n<5; n++) {
            Map<String,Id> m = new Map<String,Id>();
            Map<String,String> view = m;
            List<Map<String,String>> l = new List<Map<String,String>>{ view };
            Map<String,Map<String,String>> d = new Map<String,Map<String,String>>{ 'v' => view };
            if (route == 0) { answers.add(through(view,m,n)); }
            if (route == 1) { answers.add(through(l[0],m,n)); }
            if (route == 2) { answers.add(through(d.get('v'),m,n)); }
        }
        return String.join(answers,' ');
    }
    public static String objects() {
        List<String> answers = new List<String>();
        for (List<Object> source : new List<List<Object>>{
            new List<Object>(), new List<Object>{null}, new List<Object>{2,3},
            new List<Object>{'x',3}, new List<Object>{2,'x',3}, new List<Object>{null,2,'x'} }) {
            List<Integer> numbers = new List<Integer>{1};
            List<Object> wide = numbers;
            String s = 'ok';
            try { wide.addAll(source); } catch (Exception e) { s = e.getTypeName() + ':' + e.getMessage(); }
            answers.add(s + '/' + numbers + '/' + wide);
        }
        return String.join(answers,' ');
    }
}
