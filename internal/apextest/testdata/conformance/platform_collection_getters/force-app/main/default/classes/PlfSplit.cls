public class PlfSplit {
    public static String run() { List<String> t = new List<String>(); Account a = new Account(); List<Account> l = new List<Account>{ a }; Map<Id, Account> m = new Map<Id, Account>(new List<Account>{ new Account(Id = '001000000000001AAA') }); SObject got = m.values()[0]; got.put('Name', 'x'); t.add('valuesRow=' + (m.get('001000000000001AAA').Name)); List<Account> copy = l.clone(), deep = l.deepClone(); a.Name = 'y'; t.add('clone=' + (copy[0].Name)); t.add('deepClone=' + (deep[0].Name)); return String.join(t, ' '); }
}
