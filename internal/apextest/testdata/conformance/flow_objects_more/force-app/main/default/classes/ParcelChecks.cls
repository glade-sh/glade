public class ParcelChecks {
    private static ParcelItem item(String text) {
        ParcelItem x = new ParcelItem();
        x.label = text;
        return x;
    }
    private static String show(List<ParcelItem> items, ParcelItem x, ParcelItem y) {
        if (items == null) return 'null';
        String s = '[';
        for (ParcelItem p : items) {
            if (p == null) s += '-';
            else s += p.label + (p === x ? 'X' : (p === y ? 'Y' : '*'));
        }
        return s + ']';
    }
    private static String inspect(String name, String shape) {
        ParcelItem x = item('a');
        ParcelItem y = item('b');
        List<ParcelItem> seed = new List<ParcelItem>{x,x};
        if (shape == 'empty') seed.clear();
        if (shape == 'null') seed = null;
        if (shape == 'first') seed = new List<ParcelItem>{null,x,x};
        if (shape == 'last') seed.add(null);
        if (shape == 'only') seed = new List<ParcelItem>{null};
        if (shape == 'one') seed = new List<ParcelItem>{x};
        List<ParcelItem> spare = new List<ParcelItem>{x,x,y};
        ParcelBox b = new ParcelBox();
        b.child = x;
        b.items = seed;
        Boolean nested = name.endsWith('Box');
        Map<String,Object> inputs = new Map<String,Object>{
            'extra'=> (name == 'DropItem' && shape != 'one' ? x : y), 'spare'=>spare};
        if (nested) inputs.put('box',b);
        else inputs.put('seed',seed);
        if (name == 'ReadBox') inputs = new Map<String,Object>{'box'=>b};
        Flow.Interview i = Flow.Interview.createInterview(name,inputs);
        i.start();
        List<ParcelItem> r;
        String s = '';
        if (nested) {
            ParcelBox box = (ParcelBox)i.getVariableValue('box');
            if (name == 'ReadBox') {
                s = 'formula ' + i.getVariableValue('priorText') + '/' + i.getVariableValue('laterText') +
                    ' direct ' + i.getVariableValue('directText') + ' ';
            }
            s += 'box ' + (box === b) + ',' + (box.child === x) + ',' + box.child.label + ' ';
            r = box.items;
        } else {
            r = (List<ParcelItem>)i.getVariableValue('seed');
        }
        if (name != 'ReadBox') s += 'count ' + i.getVariableValue('total') + ' ';
        if (name == 'WalkBox') s += 'visits ' + i.getVariableValue('visits') + ' ';
        s += show(r,x,y) + ' list ' + (r === seed);
        if (r != null && !r.isEmpty() && r[0] != null) r[0].label = 'z';
        s += ' changed ' + show(r,x,y) + ' input ' + show(seed,x,y);
        if (name != 'ReadBox') {
            List<ParcelItem> other = (List<ParcelItem>)i.getVariableValue('spare');
            s += ' spare ' + show(other,x,y) + ',' + (other === spare) + ',' + (other === r);
        }
        return s;
    }
    public static String observe(String name) {
        String rows = '';
        for (String shape : new List<String>{'one','twice','first','last','only','empty','null'}) {
            rows += '\n' + name + ' ' + shape + ': ';
            try { rows += inspect(name,shape); } catch (Exception e) { rows += e.getTypeName(); }
        }
        return rows;
    }
}
