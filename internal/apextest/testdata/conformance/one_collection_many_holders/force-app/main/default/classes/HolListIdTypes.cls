public class HolListIdTypes {
    public static String run() { Object ids = new List<Id>{ '001000000000009AAA' }; Object texts = new List<String>{ '001000000000009AAA' }; return (ids instanceof List<String>) + ' ' + (ids instanceof List<Id>) + ' ' + (texts instanceof List<String>) + ' ' + (texts instanceof List<Id>); }
}
