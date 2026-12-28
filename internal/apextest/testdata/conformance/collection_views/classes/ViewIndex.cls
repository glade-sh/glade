@IsTest private class ViewIndex {
    @IsTest static void original() {
        String result;
        try {
List<Object> v = new List<Id>{null};
try { v[0] = 'bad'; } catch (TypeException e) {}
            result='ok|'+ViewRead.show(v);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
