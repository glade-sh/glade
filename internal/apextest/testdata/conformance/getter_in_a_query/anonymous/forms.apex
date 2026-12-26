String rows = 'ROWS';
{
    Ask.start('good');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nwhere ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nwhere ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nwhere ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = :Ask.word].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nwhere ' + Ask.line(r).trim();
}
{
    Ask.start('good');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nlimit ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nlimit ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nlimit ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nlimit ' + Ask.line(r).trim();
}
{
    Ask.start('good');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT 1 OFFSET :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\noffset ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT 1 OFFSET :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\noffset ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT 1 OFFSET :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\noffset ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        r = '' + [SELECT Id FROM Account WHERE Name = 'abc' LIMIT 1 OFFSET :Ask.few].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\noffset ' + Ask.line(r).trim();
}
{
    Ask.start('good');
    String r = '';
    try {
        r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nfind ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nfind ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nfind ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        r = '' + [FIND :Ask.word IN ALL FIELDS RETURNING Account(Id)].size();
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nfind ' + Ask.line(r).trim();
}
{
    Ask.start('good');
    String r = '';
    try {
        Integer n = 0;
        try {
            for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                n++;
            }
        } finally {
            r = 'turns ' + n + ' ';
        }
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nloopWord ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        Integer n = 0;
        try {
            for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                n++;
            }
        } finally {
            r = 'turns ' + n + ' ';
        }
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nloopWord ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        Integer n = 0;
        try {
            for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                n++;
            }
        } finally {
            r = 'turns ' + n + ' ';
        }
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nloopWord ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        Integer n = 0;
        try {
            for (Account a : [SELECT Id FROM Account WHERE Name = :Ask.word]) {
                n++;
            }
        } finally {
            r = 'turns ' + n + ' ';
        }
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nloopWord ' + Ask.line(r).trim();
}
{
    Ask.start('good');
    String r = '';
    try {
        Ask.record1.addError('x');
        r = 'went on';
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nrecord ' + Ask.line(r).trim();
}
{
    Ask.start('boom');
    String r = '';
    try {
        Ask.record1.addError('x');
        r = 'went on';
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nrecord ' + Ask.line(r).trim();
}
{
    Ask.start('shy');
    String r = '';
    try {
        Ask.record1.addError('x');
        r = 'went on';
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nrecord ' + Ask.line(r).trim();
}
{
    Ask.start('none');
    String r = '';
    try {
        Ask.record1.addError('x');
        r = 'went on';
    } catch (Exception e) {
        r += Ask.said(e);
    }
    rows += '\nrecord ' + Ask.line(r).trim();
}
System.assert(false, rows);
