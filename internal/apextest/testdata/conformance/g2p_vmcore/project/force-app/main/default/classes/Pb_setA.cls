public class Pb_setA {

    public static String run() {
        List<String> out = new List<String>();

        SetEqObj e1 = new SetEqObj(1); SetEqObj e1b = new SetEqObj(1); SetEqObj e2 = new SetEqObj(2);
        List<SetEqObj> l = new List<SetEqObj>{e1, e1b, e2};
        Set<SetEqObj> lit = new Set<SetEqObj>{e1, e1b, e2};
        out.add('literal=' + lit.size());
        try { Set<SetEqObj> s = new Set<SetEqObj>(); s.add(e1); s.add(e1b); out.add('add=' + s.size()); } catch (Exception e) { out.add('add=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<SetEqObj> s = new Set<SetEqObj>(); s.addAll(l); out.add('addAllList=' + s.size() + ',' + s.contains(new SetEqObj(1))); } catch (Exception e) { out.add('addAllList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<SetEqObj> s = new Set<SetEqObj>(lit); out.add('newSetSet=' + s.size() + ',' + s.contains(new SetEqObj(1))); } catch (Exception e) { out.add('newSetSet=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<SetEqObj> s = new Set<SetEqObj>(); s.addAll(lit); out.add('addAllSet=' + s.size()); } catch (Exception e) { out.add('addAllSet=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<SetEqObj> s = new Set<SetEqObj>(l); out.add('newSetList=' + s.size()); } catch (Exception e) { out.add('newSetList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('containsFresh=' + lit.contains(new SetEqObj(1))); } catch (Exception e) { out.add('containsFresh=ERR ' + e.getTypeName()); }
        try { Set<SetEqObj> s = new Set<SetEqObj>(l); out.add('removeFresh=' + s.remove(new SetEqObj(1)) + ',' + s.size()); } catch (Exception e) { out.add('removeFresh=ERR ' + e.getTypeName()); }
        try { out.add('hashNewSetList=' + new Set<SetEqHash>(new List<SetEqHash>{new SetEqHash(1), new SetEqHash(1), new SetEqHash(2)}).size()); } catch (Exception e) { out.add('hashNewSetList=ERR ' + e.getTypeName()); }
        try { Set<SetEqHash> s = new Set<SetEqHash>(); s.addAll(new List<SetEqHash>{new SetEqHash(1), new SetEqHash(1)}); out.add('hashAddAllList=' + s.size()); } catch (Exception e) { out.add('hashAddAllList=ERR ' + e.getTypeName()); }

        return String.join(out, ';');
    }
}
