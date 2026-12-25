public class PlfRestHeaders {
    public static String run() { List<String> t = new List<String>(); RestRequest r = new RestRequest(); r.addHeader('X', '1'); Map<String, String> h = r.headers; r.addHeader('Y', '2'); t.add('takenBeforeAdd=' + (h.size())); h.put('Z', '3'); t.add('takenAndPut=' + (r.headers.size())); t.add('found=' + (r.headers.get('Z'))); t.add('same=' + (h === r.headers)); return String.join(t, ' '); }
}
