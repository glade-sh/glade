@IsTest private class ViewListLong {
    @IsTest static void original() {
        String result;
        try {
Map<String,List<Long>> w =
    new Map<String,List<Integer>>{'x'=>new List<Integer>()};
w.get('x').add(2L);
            result='ok|'+ViewRead.show(w);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
