Long s = 24L;
++s;
Long sum = s + 1L;
Boolean ordered = s > 24L;
Boolean equal = s == 25L;
System.assert(false, 'R3G1=sum=' + sum + ',ordered=' + ordered + ',equal=' + equal);
