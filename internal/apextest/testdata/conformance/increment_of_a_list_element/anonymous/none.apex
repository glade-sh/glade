String rows = 'ROWS';
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.none[0]++;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx++: ' + r + ' ' + '' + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.none[0]--;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx--: ' + r + ' ' + '' + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.none[0] += 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx += 2: ' + r + ' ' + '' + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.none[0] -= 2;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx -= 2: ' + r + ' ' + '' + ' asked ' + asked;
}
{
    Inc.asked = 0;
    String r = 'done';
    try {
        Inc.none[0] = 7;
    } catch (Exception e) {
        r = Inc.said(e);
    }
    Integer asked = Inc.asked;
    rows += '\nx = 7: ' + r + ' ' + '' + ' asked ' + asked;
}
System.assert(false, rows);
