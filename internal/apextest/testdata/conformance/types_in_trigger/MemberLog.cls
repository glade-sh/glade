public class MemberLog {
    public static List<String> lines = new List<String>();
    public static String collect() {
        List<Account> batch = new List<Account>();
        for (Integer i = 0; i < 201; i++) batch.add(new Account(Name = 'row' + i));
        insert batch;
        insert new Account(Name = 'outer');
        return String.join(lines, '|');
    }
}
