public class PlfRestContext {
    public static String run() { List<String> t = new List<String>(); RestRequest r = new RestRequest(); RestContext.request = r; Map<String, String> p = RestContext.request.params; r.addParameter('a', '1'); RestContext.request.params.put('b', '2'); t.add('taken=' + (p.size())); t.add('own=' + (r.params.size())); t.add('context=' + (RestContext.request.params.size())); t.add('sameRequest=' + (RestContext.request === r)); return String.join(t, ' '); }
}
