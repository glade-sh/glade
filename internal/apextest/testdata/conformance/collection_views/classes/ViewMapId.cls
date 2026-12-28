@IsTest private class ViewMapId {
    @IsTest static void original() {
        String result;
        try {
Map<String,Id> ids = new Map<String,Id>();
Map<String,String> text = ids;
text.put('x','bad');
            result='ok|'+ViewRead.show(ids)+'|'+ViewRead.show(text);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
