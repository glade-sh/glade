public class PlfFieldsOverwrite {
    public static String run() { List<String> t = new List<String>(); Account a = new Account(Name = 'a'); Map<String, Object> f = a.getPopulatedFieldsAsMap(); f.put('Name', 'b'); t.add('map=' + (f.size())); t.add('name=' + (a.Name)); t.add('phone=' + (a.Phone)); return String.join(t, ' '); }
}
