global virtual class PrfProvider0 {
    global class WideInner01 extends PrfProvider0 { global WideInner01() {} global Integer size() { return 2; } }
    public class MidInner001 extends PrfProvider0 { public MidInner001() {} }
    private class ShutInner001 extends PrfProvider0 { private ShutInner001() {} }
    global class WideShutCtorInner extends PrfProvider0 { private WideShutCtorInner() {} }
    global static String tryMake(Type t) { if (t == null) return 'null'; try { t.newInstance(); return 'constructed'; } catch (Exception e) { return e.getTypeName(); } }
    global static String selfSee() { return tryMake(ShutInner001.class) + '|' + tryMake(MidInner001.class) + '|' + tryMake(WideInner01.class) + '|' + tryMake(WideShutCtorInner.class); }
    global static Integer touch() { new ShutInner001(); new MidInner001(); new WideInner01(); new WideShutCtorInner(); return 4; }
}
