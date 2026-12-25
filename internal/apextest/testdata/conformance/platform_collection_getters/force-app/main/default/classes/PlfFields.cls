public class PlfFields {
    public static String run() { List<String> t = new List<String>(); Account a = new Account(Name = 'a'); Map<String, Object> f = a.getPopulatedFieldsAsMap(); Set<String> k = f.keySet(); a.Phone = '1'; a.Name = 'b'; t.add('takenBeforeWrite=' + (f.size())); t.add('taken=' + (f.containsKey('Phone'))); t.add('changedValue=' + (f.get('Name'))); t.add('keys=' + (k.size())); t.add('now=' + (a.getPopulatedFieldsAsMap().size())); t.add('same=' + (a.getPopulatedFieldsAsMap() === a.getPopulatedFieldsAsMap())); return String.join(t, ' '); }
}
