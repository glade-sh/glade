trigger TmdForCall on Account (before insert) {
  if (Trigger.new[0].Name != 'forCall') return;
  List<String> l() { return new List<String>{ 'a', 'b' }; } String o = ''; for (String s : l()) { o += s; } Trigger.new[0].Description = o;
}
