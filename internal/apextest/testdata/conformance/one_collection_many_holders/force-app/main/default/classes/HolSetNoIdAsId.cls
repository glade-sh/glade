public class HolSetNoIdAsId {
    public static String run() { Object o = new Set<String>{ 'no id at all' }; Set<Id> ids = (Set<Id>) o; return '' + ids.size(); }
}
