public class PlfRestParams {
    public static String run() { List<String> t = new List<String>(); RestRequest r = new RestRequest(); r.params.put('a', '1'); Map<String, String> p = r.params; p.put('b', '2'); t.add('takenAndPut=' + (r.params.size())); r.addParameter('c', '3'); t.add('takenBeforeAdd=' + (p.size())); t.add('now=' + (r.params.size())); t.add('same=' + (p === r.params)); t.add('sameTwice=' + (r.params === r.params)); return String.join(t, ' '); }
}
