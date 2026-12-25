public class HolSetIdTypes {
    public static String run() { Object ids = new Set<Id>{ '001000000000009AAA' }; Object texts = new Set<String>{ '001000000000009AAA' }; return (ids instanceof Set<String>) + ' ' + (ids instanceof Set<Id>) + ' ' + (texts instanceof Set<String>) + ' ' + (texts instanceof Set<Id>); }
}
