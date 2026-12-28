@IsTest private class ViewEmptyCast {
    @IsTest static void original() {
        String result;
        try {
List<Double> a = new List<Double>();
List<Decimal> b = (List<Decimal>)a;
            result='ok|'+ViewRead.show(b);
        } catch(Exception ex) {result=ViewRead.err(ex);}
        System.assert(false,result);
    }
}
