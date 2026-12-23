List<String> l = new List<String>();
for (Integer i = 0; i < 30; i++) { l.add(HeapHolder.big(i)); }
Test.startTest();
for (Integer i = 0; i < 20; i++) { l.add(HeapHolder.big(100 + i)); }
Test.stopTest();
for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(1000 + i)); }
