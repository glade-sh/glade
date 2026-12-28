@IsTest
public class ArgumentViewTest {
    static String pick(Iterable<String> x) { return 'I'; }
    static String pick(Object x) { return 'O'; }
    @IsTest static void collections() {
        System.assert(false, 'got ' + pick(new Set<Id>()) + pick(new Set<String>()) + pick(new List<Id>()) + pick(new List<String>()));
    }
    @IsTest static void numbers() {
        Integer i = 1; Long l = 2; Boolean b = true;
        Object one = b ? i : l;
        Object two = !b ? l : i;
        Object direct = i;
        System.assert(false, 'got ' + ArgumentView.reverse(i) + ',' + ArgumentView.reverse(l) + ',' + (one instanceof Integer) + ',' + (two instanceof Integer) + ',' + (direct instanceof Integer));
    }
}
