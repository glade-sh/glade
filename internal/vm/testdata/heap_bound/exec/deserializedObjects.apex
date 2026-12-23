List<Object> kept = new List<Object>();
for (Integer i = 0; i < 90; i++) {
    String body = '{"text":"' + HeapHolder.big(i) + '","items":["a","b"]}';
    HeapHolder holder = (HeapHolder) JSON.deserialize(body, HeapHolder.class);
    kept.add(holder);
    kept.add(JSON.deserializeUntyped(body));
}
