public class PlfRestResponse {
    public static String run() { List<String> t = new List<String>(); RestResponse r = new RestResponse(); r.addHeader('X', '1'); Map<String, String> h = r.headers; r.addHeader('Y', '2'); t.add('takenBeforeAdd=' + (h.size())); h.put('Z', '3'); t.add('takenAndPut=' + (r.headers.size())); return String.join(t, ' '); }
}
