public class SnRow {
    void run() {
        Object o;
        o = [SELECT LastName FROM Contact][0]?.LastName;
        o = [SELECT LastName FROM Contact][0].LastName;
        o = [SELECT LastName FROM Contact LIMIT 1].LastName;
        o = [SELECT LastName FROM Contact LIMIT 1]?.LastName;
        o = [SELECT Account.Name FROM Contact][0].Account.Name;
        o = [SELECT Account.Name FROM Contact LIMIT 1].Account.Name;
        o = [SELECT LastName FROM Contact][0].get('LastName');
    }
}
