trigger TmdStmtAfter on Account (before insert) {
  if (Trigger.new[0].Name != 'stmtAfter') return;
  String o = 'a'; void f() { o += 'f'; } f(); o += 'b'; void g() { o += 'g'; } g(); f(); Trigger.new[0].Description = o;
}
