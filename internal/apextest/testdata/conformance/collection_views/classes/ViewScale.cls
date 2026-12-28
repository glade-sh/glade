@IsTest private class ViewScale {
    @IsTest static void original() {
        String result;
        try {
List<Decimal> d = new List<Integer>{3};
Decimal x = d.get(0).setScale(2);
            result='ok|'+'scaled='+String.valueOf(x)+'|'+ViewRead.kind(d.get(0));
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
