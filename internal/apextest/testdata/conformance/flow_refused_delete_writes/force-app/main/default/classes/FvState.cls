public class FvState { public static List<String> log = new List<String>(); public static void add(String s, Boolean before, Integer n) { log.add(s + (before ? 'B' : 'A') + n); } }
