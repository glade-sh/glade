public class NullMember {
    private static Integer calls;
    private static Boolean answer;
    private static Boolean touch;
    public Boolean equals(Object other) {
        calls++;
        if (touch) { return other.equals(this); }
        return answer;
    }
    public static String initial() {
        calls = 0;
        answer = true;
        touch = false;
        List<NullMember> a = new List<NullMember>{new NullMember()};
        List<NullMember> b = new List<NullMember>{null};
        String r = 'right=' + (a == b) + '/' + calls + ' left=' + (b == a) + '/' + calls;
        r += ' both=' + (b == new List<NullMember>{null}) + '/' + calls;
        r += ' method=' + a.equals(b) + '/' + calls;
        answer = false;
        return r + ' unequal=' + (a != b) + '/' + calls;
    }
    public static String later() {
        calls = 0;
        answer = true;
        touch = false;
        List<NullMember> a = new List<NullMember>{new NullMember(),new NullMember()};
        List<NullMember> b = new List<NullMember>{new NullMember(),null};
        String r = 'second=' + (a == b) + '/' + calls;
        touch = true;
        try { r += ' touch=' + (new List<NullMember>{new NullMember()} == new List<NullMember>{null}); }
        catch (Exception e) { r += ' ' + e.getTypeName(); }
        return r + '/' + calls;
    }
    public static void checkNull() {
        calls = 0;
        answer = true;
        touch = false;
        System.assertEquals(new List<NullMember>{new NullMember()}, new List<NullMember>{null});
        System.assert(false, 'got calls=' + calls);
    }
}
