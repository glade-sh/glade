String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        ++Inc.lists.get('a')[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n++x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        --Inc.lists.get('a')[0];
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\n--x: ' + r + ' ' + Inc.lists + ' asked ' + asked;
}
System.assert(false, rows);
