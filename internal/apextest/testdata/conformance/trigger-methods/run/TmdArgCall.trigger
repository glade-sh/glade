trigger TmdArgCall on Account (before insert) {
  if (Trigger.new[0].Name != 'argCall') return;
  String a(String s) { return '<' + s + '>'; } Trigger.new[0].Description = a(a(a('x')));
}
