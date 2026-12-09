List<String> out = new List<String>();

        List<G2p013SetEqObj> l = new List<G2p013SetEqObj>{new G2p013SetEqObj(1), new G2p013SetEqObj(1), new G2p013SetEqObj(2)};
        Iterable<G2p013SetEqObj> it = l;
        try { Set<G2p013SetEqObj> s = new Set<G2p013SetEqObj>(); s.addAll(it); out.add('addAllIterable=' + s.size()); } catch (Exception e) { out.add('addAllIterable=ERR ' + e.getTypeName() + ':' + e.getMessage()); }
        try { Set<G2p013SetEqHash> s = new Set<G2p013SetEqHash>(); Iterable<G2p013SetEqHash> hi = new List<G2p013SetEqHash>{new G2p013SetEqHash(1), new G2p013SetEqHash(1)}; s.addAll(hi); out.add('hashAddAllIterable=' + s.size()); } catch (Exception e) { out.add('hashAddAllIterable=ERR ' + e.getTypeName() + ':' + e.getMessage()); }

System.debug('OBS|' + String.join(out, ';'));
