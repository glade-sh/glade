String rows = 'ROWS';
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.make().label = Turn.text();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a call: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.none().label = Turn.text();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a null call: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        x.label = Turn.text();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a null local: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        Turn y = x;
        x.label = (x = new Turn('new')).label + '!';
        r = y.label + ' ' + x.label;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a local replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.kept = new Turn('old');
        Turn y = Turn.kept;
        Turn.kept.label = Turn.swap().label + '!';
        r = y.label + ' ' + Turn.kept.label;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a static replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        x.label = (x = new Turn('new')).label + '!';
        r = x.label;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield of a null local filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Account a = new Account(Name = 'old');
        Account b = a;
        a.Name = (a = new Account(Name = 'new')).Name + '!';
        r = b.Name + ' ' + a.Name;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nrecord field replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Account a;
        a.Name = Turn.text();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nrecord field of null: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 1 };
        l[Turn.index()] = Turn.value();
        r = '' + l;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist element: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 0, 0, 0 };
        Integer i = 0;
        l[i] = i = 2;
        r = l + ' ' + i;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist element index changed: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 0, 0, 0 };
        Integer i = 0;
        l[i++] = i;
        r = l + ' ' + i;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist element index incremented: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 0 };
        List<Integer> k = l;
        l[0] = (l = new List<Integer>{ 7 }).size();
        r = k + ' ' + l;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 1 };
        l[3] = Turn.value();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist element out of bounds: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l;
        l[Turn.index()] = Turn.value();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull list: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.make().numbers[Turn.index()] = Turn.value();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist of a call: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        List<Integer> l = new List<Integer>{ 1 };
        l[Turn.index()] = Turn.boom();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nvalue throws: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn a = new Turn('a');
        Turn b = new Turn('b');
        Turn.make().label = Turn.make().label = Turn.text();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nchain: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Integer i = 1;
        i = i++ + i;
        r = '' + i;
        i = i++;
        r += ' ' + i;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal from itself: ' + r + ' [' + Turn.trail + ']';
}
System.assert(false, rows);
