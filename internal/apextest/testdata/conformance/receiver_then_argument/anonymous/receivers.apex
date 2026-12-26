String rows = 'ROWS';
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = x.told(x = new Turn('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = ((Turn) x).told(x = new Turn('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal through Object cast: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = x.told(x = new TurnOther('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal overridden: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = x.told2(Turn.text(), x = new Turn('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal second argument: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = x.told(x = null);
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlocal set to null: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        r = x.told(x = new Turn('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull local filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        r = x.told(Turn.text());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull local, argument runs: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        r = '' + x?.told(Turn.text());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull safe, argument runs: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x;
        r = '' + x?.told(x = new Turn('new'));
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull safe filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.kept = new Turn('old');
        r = Turn.kept.told(Turn.swap());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nstatic: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.kept = null;
        r = Turn.kept.told(Turn.swap());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull static filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.property = new Turn('old');
        r = Turn.property.told(Turn.swapProperty());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nstatic property: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        x.next = new Turn('old');
        r = x.next.told(x.swapNext());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nfield: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        r = x.next.told(x.swapNext());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull field filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        x.next = new Turn('old');
        r = x.nextTold();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nown field: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        r = x.nextTold();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nown null field filled: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        x.next = new Turn('old');
        r = x.thisNextTold();
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nthis field: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('a');
        x.next = new Turn('old');
        Turn y = new Turn('b');
        y.next = new Turn('new');
        r = x.next.told(x = y);
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nholder replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.many = new List<Turn>{ new Turn('old') };
        r = Turn.many[0].told(Turn.swapMany());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist element: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.many = new List<Turn>{ new Turn('old') };
        r = Turn.many.get(0).told(Turn.swapMany());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist get: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn.many = new List<Turn>{ new Turn('old') };
        r = Turn.many[0].told(Turn.swapList());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nlist replaced: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        r = Turn.make().told(Turn.text());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nmethod receiver: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        r = Turn.none().told(Turn.text());
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nnull method receiver: ' + r + ' [' + Turn.trail + ']';
}
{
    Turn.trail = '';
    String r = '';
    try {
        Turn x = new Turn('old');
        r = x.label + ' ' + (x = new Turn('new')).label + ' ' + x.label;
    } catch (Exception e) {
        r += e.getTypeName();
    }
    rows += '\nconcat: ' + r + ' [' + Turn.trail + ']';
}
System.assert(false, rows);
