public class Pb_setI {

    public static String run() {
        List<String> out = new List<String>();

        List<SetEqObj> l = new List<SetEqObj>{new SetEqObj(1), new SetEqObj(1), new SetEqObj(2)};
        Iterable<SetEqObj> it = l;
        try { Set<SetEqObj> s = new Set<SetEqObj>(); s.addAll(it); out.add('addAllIterable=' + s.size()); } catch (Exception e) { out.add('addAllIterable=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<SetEqHash> s = new Set<SetEqHash>(); Iterable<SetEqHash> hi = new List<SetEqHash>{new SetEqHash(1), new SetEqHash(1)}; s.addAll(hi); out.add('hashAddAllIterable=' + s.size()); } catch (Exception e) { out.add('hashAddAllIterable=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

        return String.join(out, ';');
    }
}
