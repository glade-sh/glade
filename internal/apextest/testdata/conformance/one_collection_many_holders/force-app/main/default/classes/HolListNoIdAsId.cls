public class HolListNoIdAsId {
    public static String run() { Object o = new List<String>{ 'no id at all' }; List<Id> ids = (List<Id>) o; return '' + ids.size(); }
}
