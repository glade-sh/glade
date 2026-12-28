@IsTest private class ViewStorage {
    @IsTest static void afterScale() {
        List<Integer> src=new List<Integer>{3}; List<Decimal> v=src; String result='ok';
        try { result=String.valueOf(v.get(0).setScale(2)); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterIndex() {
        List<Id> src=new List<Id>{null}; List<Object> v=src; String result='ok';
        try { v[0]='bad'; } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterAddId() {
        List<Id> src=new List<Id>{null}; List<Object> v=src; String result='ok';
        try { v.add('bad'); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterMapPrefix() {
        Map<String,Map<String,Id>> src=new Map<String,Map<String,Id>>{'x'=>new Map<String,Id>()}; Map<String,Map<String,String>> v=src; String result='ok';
        try { v.get('x').putAll(new Map<String,String>{'a'=>null,'b'=>'bad'}); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterListLong() {
        Map<String,List<Integer>> src=new Map<String,List<Integer>>{'x'=>new List<Integer>()}; Map<String,List<Long>> v=src; String result='ok';
        try { v.get('x').add(2L); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterMapId() {
        Map<String,Id> src=new Map<String,Id>(); Map<String,String> v=src; String result='ok';
        try { result=String.valueOf(v.put('x','bad')); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
    @IsTest static void afterSplit() {
        List<String> src='a,b'.split(','); List<Object> v=src; String result='ok';
        try { v.add(1); } catch(Exception ex) { result=ViewRead.err(ex); }
        System.assert(false,result+'|source='+ViewRead.show(src)+'|view='+ViewRead.show(v)+'|same='+((Object)src===(Object)v));
    }
}
