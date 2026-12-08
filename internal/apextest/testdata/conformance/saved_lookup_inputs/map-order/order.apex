class ControlException extends Exception {}
class Writer {
    void fill(Map<String, String> values, Integer mode) {
        if (mode == 3) values = new Map<String, String>();
        values.put('firstKey', 'a');
        values.put('thirdKey', 'b');
        values.put('middleKey', 'c');
        if (mode == 2) insert new Account();
        if (mode == 1 || mode == 3) throw new ControlException();
    }
}
List<String> result = new List<String>();
for (Integer mode : new List<Integer>{0, 1, 2, 3}) {
    Map<String, String> values = new Map<String, String>();
    try {
        new Writer().fill(values, mode);
    } catch (Exception error) {}
    values.put('afterKey', 'd');
    result.add(JSON.serialize(values));
}
System.assert(false, 'R3G1=' + JSON.serialize(result));
