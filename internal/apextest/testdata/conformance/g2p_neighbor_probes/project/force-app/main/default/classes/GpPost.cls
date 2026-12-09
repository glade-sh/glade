@IsTest private class GpPost {
 @IsTest static void listInc() { final List<Integer> v = new List<Integer>{1}; Integer x = v[0]++; }
 @IsTest static void listDec() { final List<Integer> v = new List<Integer>{1}; Integer x = v[0]--; }
 @IsTest static void arrInc() { final Integer[] v = new Integer[]{1}; Integer x = v[0]++; }
 @IsTest static void arrDec() { final Integer[] v = new Integer[]{1}; Integer x = v[0]--; }
 @IsTest static void argument() { final List<Integer> v = new List<Integer>{1}; String s = String.valueOf(v[0]++); }
 @IsTest static void discarded() { final List<Integer> v = new List<Integer>{1}; v[0]++; System.assertEquals(2, v[0]); }
 @IsTest static void nonFinal() { List<Integer> v = new List<Integer>{1}; Integer x = v[0]++; System.assertEquals(1, x); }
 static Integer ret() { final List<Integer> v = new List<Integer>{1}; return v[0]++; }
 @IsTest static void returned() { Integer x = ret(); }
 static List<Integer> shared = new List<Integer>{1};
 static Integer take(List<Integer> p) { Integer x = p[0]++; return x; }
 @IsTest static void parameter() { System.assertEquals(1, take(new List<Integer>{1})); }
 @IsTest static void staticField() { Integer x = shared[0]++; System.assertEquals(1, x); }
 @IsTest static void prefix() { List<Integer> v = new List<Integer>{1}; Integer x = ++v[0]; System.assertEquals(2, x); }
}