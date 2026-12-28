public class RemovalChecks {
    private static PlainMark makePlainMark(String label, Integer code) {
        PlainMark m = new PlainMark();
        m.label = label;
        m.code = code;
        return m;
    }
    private static String tryPlainMark(String name, String shape) {
        PlainMark x = makePlainMark('a', 1), y = makePlainMark('b', 2);
        PlainMark other = makePlainMark('a', 1);
        List<PlainMark> seed = new List<PlainMark>{y,x,y};
        PlainMark extra = x;
        if (shape == 'absent') extra = makePlainMark('c', 3);
        if (shape == 'fields') extra = other;
        if (shape == 'code') extra = makePlainMark('d', 1);
        if (shape == 'earlier') seed = new List<PlainMark>{other,y,x};
        if (shape == 'twice') seed = new List<PlainMark>{x,y,x};
        if (shape == 'twiceLater') seed = new List<PlainMark>{y,x,x};
        if (shape == 'only') seed = new List<PlainMark>{x};
        if (shape == 'nullKey') { seed = new List<PlainMark>{y,null,x,null}; extra = null; }
        if (shape == 'nullFirst') seed = new List<PlainMark>{null,x,x};
        if (shape == 'nullLast') seed = new List<PlainMark>{x,x,null};
        if (shape == 'empty') seed.clear();
        if (shape == 'nullList') seed = null;
        if (shape.startsWith('child')) {
            x.child = new ChildMark();
            x.child.tag = 't';
            other.child = new ChildMark();
            other.child.tag = shape == 'childDiff' ? 'u' : 't';
            if (shape == 'childRef') other.child = x.child;
            if (shape != 'childSame') extra = other;
        }
        PlainMarkBox box = new PlainMarkBox();
        box.items = seed;
        Boolean nested = name.endsWith('Box');
        Map<String,Object> inputs = new Map<String,Object>{'extra'=>extra};
        if (nested) inputs.put('box',box);
        else inputs.put('seed',seed);
        Flow.Interview interview = Flow.Interview.createInterview(name,inputs);
        interview.start();
        List<PlainMark> result;
        if (nested) result = ((PlainMarkBox)interview.getVariableValue('box')).items;
        else result = (List<PlainMark>)interview.getVariableValue('seed');
        Integer calls = 0;
        String s = result == null ? 'null' : '[';
        if (result != null) {
            for (PlainMark m : result) {
                s += m == null ? '-' : (m === x ? 'X' : (m === y ? 'Y' : (m === other ? 'O' : '*')));
            }
            s += ']';
        }
        return s;
    }
    public static String checkPlainMark(String name) {
        String s = name;
        for (String shape : new List<String>{'same','absent','fields','code','earlier','twice','twiceLater',
                'only','nullKey','nullFirst','nullLast','empty','nullList','childSame','childRef','childFields','childDiff'}) {
            s += '|' + shape + ':';
            try { s += tryPlainMark(name, shape); }
            catch (Exception ex) { s += ex.getTypeName(); }
        }
        return s;
    }
    private static EqualMark makeEqualMark(String label, Integer code) {
        EqualMark m = new EqualMark();
        m.label = label;
        m.code = code;
        return m;
    }
    private static String tryEqualMark(String name, String shape) {
        EqualMark x = makeEqualMark('a', 1), y = makeEqualMark('b', 2);
        EqualMark other = makeEqualMark('a', 1);
        List<EqualMark> seed = new List<EqualMark>{y,x,y};
        EqualMark extra = x;
        if (shape == 'absent') extra = makeEqualMark('c', 3);
        if (shape == 'fields') extra = other;
        if (shape == 'code') extra = makeEqualMark('d', 1);
        if (shape == 'earlier') seed = new List<EqualMark>{other,y,x};
        if (shape == 'twice') seed = new List<EqualMark>{x,y,x};
        if (shape == 'twiceLater') seed = new List<EqualMark>{y,x,x};
        if (shape == 'only') seed = new List<EqualMark>{x};
        if (shape == 'nullKey') { seed = new List<EqualMark>{y,null,x,null}; extra = null; }
        if (shape == 'nullFirst') seed = new List<EqualMark>{null,x,x};
        if (shape == 'nullLast') seed = new List<EqualMark>{x,x,null};
        if (shape == 'empty') seed.clear();
        if (shape == 'nullList') seed = null;
        if (shape.startsWith('child')) {
            x.child = new ChildMark();
            x.child.tag = 't';
            other.child = new ChildMark();
            other.child.tag = shape == 'childDiff' ? 'u' : 't';
            if (shape == 'childRef') other.child = x.child;
            if (shape != 'childSame') extra = other;
        }
        EqualMarkBox box = new EqualMarkBox();
        box.items = seed;
        Boolean nested = name.endsWith('Box');
        Map<String,Object> inputs = new Map<String,Object>{'extra'=>extra};
        if (nested) inputs.put('box',box);
        else inputs.put('seed',seed);
        EqualMark.calls = 0;
        Flow.Interview interview = Flow.Interview.createInterview(name,inputs);
        interview.start();
        List<EqualMark> result;
        if (nested) result = ((EqualMarkBox)interview.getVariableValue('box')).items;
        else result = (List<EqualMark>)interview.getVariableValue('seed');
        Integer calls = EqualMark.calls;
        String s = result == null ? 'null' : '[';
        if (result != null) {
            for (EqualMark m : result) {
                s += m == null ? '-' : (m === x ? 'X' : (m === y ? 'Y' : (m === other ? 'O' : '*')));
            }
            s += ']';
        }
        return s + '/' + calls;
    }
    public static String checkEqualMark(String name) {
        String s = name;
        for (String shape : new List<String>{'same','absent','fields','code','earlier','twice','twiceLater',
                'only','nullKey','nullFirst','nullLast','empty','nullList','childSame','childRef','childFields','childDiff'}) {
            s += '|' + shape + ':';
            try { s += tryEqualMark(name, shape); }
            catch (Exception ex) { s += ex.getTypeName(); }
        }
        return s;
    }
}
