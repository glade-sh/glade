Map<String, Object> src = new Map<String, Object>();
for (Integer i = 0; i < 20; i++) { src.put('k' + i, HeapHolder.big(i)); }
String text = JSON.serialize(src);
List<Object> keep = new List<Object>();
for (Integer i = 0; i < 10; i++) { keep.add(JSON.deserializeUntyped(text)); }
