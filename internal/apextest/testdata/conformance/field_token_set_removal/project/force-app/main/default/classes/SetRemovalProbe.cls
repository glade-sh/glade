public class SetRemovalProbe {
    public static Integer fieldDuring() {
        Set<Schema.SObjectField> xs = new Set<Schema.SObjectField>{Account.Name, Account.Description};
        for (Schema.SObjectField x : xs) {
            xs.remove(x);
        }
        return xs.size();
    }

    public static Integer fieldAfter() {
        Set<Schema.SObjectField> xs = new Set<Schema.SObjectField>{Account.Name, Account.Description};
        List<Schema.SObjectField> seen = new List<Schema.SObjectField>();
        for (Schema.SObjectField x : xs) {
            seen.add(x);
        }
        for (Schema.SObjectField x : seen) {
            xs.remove(x);
        }
        return xs.size();
    }

    public static Integer stringDuring() {
        Set<String> xs = new Set<String>{'Name', 'Description'};
        for (String x : xs) {
            xs.remove(x);
        }
        return xs.size();
    }

    public static Integer stringAfter() {
        Set<String> xs = new Set<String>{'Name', 'Description'};
        List<String> seen = new List<String>();
        for (String x : xs) {
            seen.add(x);
        }
        for (String x : seen) {
            xs.remove(x);
        }
        return xs.size();
    }
}
