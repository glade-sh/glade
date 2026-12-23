String row = 'abcdefghij'.repeat(100);
List<String> rows = new List<String>();
for (Integer i = 0; i < 400; i++) { rows.add(row + i); }
String all = String.join(rows, ',');
List<List<String>> keep = new List<List<String>>();
for (Integer i = 0; i < 40; i++) { keep.add((all + i).split(',')); }
