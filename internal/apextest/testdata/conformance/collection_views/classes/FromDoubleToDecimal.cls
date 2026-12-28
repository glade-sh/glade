@IsTest private class FromDoubleToDecimal {
    @IsTest static void castEmpty() {
        List<Double> a=new List<Double>{}; String s='';
        try {
            List<Decimal> v=(List<Decimal>)a;
            s='ok|same='+((Object)a===(Object)v)+'|view='+ViewRead.show(v);

        } catch(Exception ex) { s=ViewRead.err(ex); }
        System.assert(false,s+'|source='+ViewRead.show(a));
    }
    @IsTest static void castFilled() {
        List<Double> a=new List<Double>{Double.valueOf('3')}; String s='';
        try {
            List<Decimal> v=(List<Decimal>)a;
            s='ok|same='+((Object)a===(Object)v)+'|view='+ViewRead.show(v);
            try { s+='|value='+ViewRead.kind(v.get(0)); } catch(Exception e) { s+='|value='+ViewRead.err(e); }
            try { s+='|div='+String.valueOf(v.get(0)/2); } catch(Exception e) { s+='|div='+ViewRead.err(e); }
            try { s+='|text='+String.valueOf(v.get(0)); } catch(Exception e) { s+='|text='+ViewRead.err(e); }
            try { s+='|scale='+String.valueOf(v.get(0).setScale(2)); } catch(Exception e) { s+='|scale='+ViewRead.err(e); }
        } catch(Exception ex) { s=ViewRead.err(ex); }
        System.assert(false,s+'|source='+ViewRead.show(a));
    }
    @IsTest static void control() {
        List<Double> a=new List<Double>{Double.valueOf('3')}; System.assertEquals(1,a.size());
    }
}
