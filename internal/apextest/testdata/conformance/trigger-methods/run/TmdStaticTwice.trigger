trigger TmdStaticTwice on Account (before insert) {
  if (Trigger.new[0].Name != 'staticTwice') return;
  static Integer n = 0; Integer up() { n++; return n; } Integer now = up(); if (Trigger.new[0].AccountNumber == null) { insert new Account(Name = Trigger.new[0].Name, AccountNumber = 'x'); } TmdUse.log += now + ','; Trigger.new[0].Description = TmdUse.log + n;
}
