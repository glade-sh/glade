String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.plain[Inc.index()]++;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx++: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.plain[Inc.index()]--;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx--: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.plain[Inc.index()] += 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx += 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.plain[Inc.index()] -= 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx -= 2: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.plain[Inc.index()] = 7;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx = 7: ' + r + ' ' + Inc.plain + ' asked ' + asked;
}
System.assert(false, rows);
