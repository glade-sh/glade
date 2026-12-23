String s = 'x'.repeat(100000);
for (Integer i = 0; i < 20; i++) { s = s + s; }
