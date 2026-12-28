@IsTest private class ViewMapPrefix {
    @IsTest static void original() {
        String result;
        try {
Map<String,Map<String,String>> w =
    new Map<String,Map<String,Id>>{'x'=>new Map<String,Id>()};
try {
    w.get('x').putAll(new Map<String,String>{'a'=>null,'b'=>'bad'});
} catch (StringException e) {}
            result='ok|'+ViewRead.show(w);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
