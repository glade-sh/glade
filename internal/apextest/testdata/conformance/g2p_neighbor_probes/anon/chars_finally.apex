String s = String.fromCharArray(new List<Integer>{92,117,48,48,90,90}); try { s.getChars(); } finally { System.assert(false, 'OBS|finally ran'); }
