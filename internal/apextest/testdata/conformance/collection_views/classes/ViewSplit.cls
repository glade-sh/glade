@IsTest private class ViewSplit {
    @IsTest static void original() {
        String result;
        try {
List<Object> parts = 'a,b'.split(',');
parts.add(1);
            result='ok|'+ViewRead.show(parts);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
