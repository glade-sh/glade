List<String> out = new List<String>();

        G2p013SetEqObj e1 = new G2p013SetEqObj(1); G2p013SetEqObj e1b = new G2p013SetEqObj(1); G2p013SetEqObj e2 = new G2p013SetEqObj(2);
        List<G2p013SetEqObj> l = new List<G2p013SetEqObj>{e1, e1b, e2};
        Set<G2p013SetEqObj> lit = new Set<G2p013SetEqObj>{e1, e1b, e2};
        out.add('literal=' + lit.size());
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(); s.add(e1); s.add(e1b); out.add('add=' + s.size()); } catch (Exception e) { out.add('add=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(); s.addAll(l); out.add('addAllList=' + s.size() + ',' + s.contains(new G2p013SetEqObj(1))); } catch (Exception e) { out.add('addAllList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(lit); out.add('newSetSet=' + s.size() + ',' + s.contains(new G2p013SetEqObj(1))); } catch (Exception e) { out.add('newSetSet=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(); s.addAll(lit); out.add('addAllSet=' + s.size()); } catch (Exception e) { out.add('addAllSet=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(l); out.add('newSetList=' + s.size()); } catch (Exception e) { out.add('newSetList=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { out.add('containsFresh=' + lit.contains(new G2p013SetEqObj(1))); } catch (Exception e) { out.add('containsFresh=ERR ' + e.getTypeName()); }
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(l); out.add('removeFresh=' + s.remove(new G2p013SetEqObj(1)) + ',' + s.size()); } catch (Exception e) { out.add('removeFresh=ERR ' + e.getTypeName()); }
        try { out.add('hashNewSetList=' + new Set<G2p013SetEqHash>(new List<G2p013SetEqHash>{new G2p013SetEqHash(1), new G2p013SetEqHash(1), new G2p013SetEqHash(2)}).size()); } catch (Exception e) { out.add('hashNewSetList=ERR ' + e.getTypeName()); }
        try { Set<G2p013SetEqHash> s = new Set<G2p013SetEqHash>(); s.addAll(new List<G2p013SetEqHash>{new G2p013SetEqHash(1), new G2p013SetEqHash(1)}); out.add('hashAddAllList=' + s.size()); } catch (Exception e) { out.add('hashAddAllList=ERR ' + e.getTypeName()); }

System.debug('OBS|' + String.join(out, ';'));
