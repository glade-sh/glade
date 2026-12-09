public class GpSave {
 public static void listInc() { final List<Integer> v = new List<Integer>{1}; Integer x = v[0]++; }
 public static void listDec() { final List<Integer> v = new List<Integer>{1}; Integer x = v[0]--; }
 public static void arrInc() { final Integer[] v = new Integer[]{1}; Integer x = v[0]++; }
 public static void arrDec() { final Integer[] v = new Integer[]{1}; Integer x = v[0]--; }
 public static void argument() { final List<Integer> v = new List<Integer>{1}; String s = String.valueOf(v[0]++); }
 public static void discarded() { final List<Integer> v = new List<Integer>{1}; v[0]++; System.assertEquals(2, v[0]); }
 public static void nonFinal() { List<Integer> v = new List<Integer>{1}; Integer x = v[0]++; System.assertEquals(1, x); }
 public static void nullInteger() { System.FeatureManagement.setPackageIntegerValue(null, 7); }
 public static void nullBoolean() { System.FeatureManagement.setPackageBooleanValue(null, true); }
 public static String chars(List<Integer> u) { return JSON.serialize(String.fromCharArray(u).getChars()); }
}