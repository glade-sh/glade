public class ParcelProbe {
    private static ParcelItem item(String label) {
        ParcelItem i = new ParcelItem();
        i.label = label;
        i.note = 'keep';
        i.quantity = 3;
        i.ready = false;
        return i;
    }
    private static String show(ParcelItem i) {
        return i.label + ',' + i.note + ',' + i.quantity + ',' + i.ready;
    }
    private static Flow.Interview run(String name, Map<String,Object> values) {
        Flow.Interview i = Flow.Interview.createInterview(name, values);
        i.start();
        return i;
    }
    private static String single(String version) {
        ParcelItem x = item('old');
        ParcelItem y = item('spare');
        Flow.Interview i = run('EditItem' + version, new Map<String,Object>{'seed'=>x,'untouched'=>y});
        ParcelItem result = (ParcelItem)i.getVariableValue('result');
        ParcelItem seed = (ParcelItem)i.getVariableValue('seed');
        ParcelItem echo = (ParcelItem)i.getVariableValue('echo');
        return show(result) + ' seed ' + seed.label + ' original ' + x.label +
            ' same ' + (result === x) + ',' + (seed === x) + ',' + (result === seed) + ',' + (echo === y);
    }
    private static String many(String version) {
        ParcelItem x = item('first');
        List<ParcelItem> items = new List<ParcelItem>{x,item('last')};
        Flow.Interview i = run('EditItems' + version, new Map<String,Object>{'seed'=>items});
        List<ParcelItem> result = (List<ParcelItem>)i.getVariableValue('result');
        List<ParcelItem> seed = (List<ParcelItem>)i.getVariableValue('seed');
        List<ParcelItem> copied = (List<ParcelItem>)i.getVariableValue('copied');
        return show(result[0]) + ',' + result[1].label + ' text ' + i.getVariableValue('edited') +
            ' seed ' + seed[0].label + ' copy ' + copied[0].label + ' original ' + x.label +
            ' same ' + (result[0] === x) + ',' + (seed[0] === x) + ',' + (copied[0] === x) +
            ',' + (seed === items) + ',' + (copied === seed);
    }
    private static String nested(String version) {
        ParcelBox b = new ParcelBox();
        b.child = item('child');
        b.items = new List<ParcelItem>{item('one'), item('two')};
        Flow.Interview i = run('EditBox' + version, new Map<String,Object>{'box'=>b});
        ParcelBox box = (ParcelBox)i.getVariableValue('box');
        return box.child.label + ',' + box.items[0].label + ',' + box.items[1].label +
            ' text ' + i.getVariableValue('edited') + ' original ' + b.child.label + ',' + b.items[0].label +
            ' same ' + (box === b) + ',' + (box.child === b.child) + ',' + (box.items[0] === b.items[0]);
    }
    public static String observe() {
        String answer = '';
        for (String v : new List<String>{'62','67'}) {
            answer += '\nsingle ' + v + ': ';
            try { answer += single(v); } catch (Exception e) { answer += e.getTypeName(); }
            answer += '\nmany ' + v + ': ';
            try { answer += many(v); } catch (Exception e) { answer += e.getTypeName(); }
            answer += '\nnested ' + v + ': ';
            try { answer += nested(v); } catch (Exception e) { answer += e.getTypeName(); }
        }
        return answer;
    }
}
