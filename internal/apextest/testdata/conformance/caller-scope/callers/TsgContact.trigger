trigger TsgContact on Contact (before insert, after insert) {
  String lone = 'L';
  String lit = 'M';
  Integer cnt = 1;
  if (Trigger.isBefore) {
    Contact con = Trigger.new[0];
    String out = TsgStat.getLone() + '|' + TsgStat.getLit() + '|' + TsgStat.write();
    con.Description = out + '|' + lone + lit + cnt;
  } else {
    throw new IllegalArgumentException('OBS|' + Trigger.new[0].Description + '|' + TsgStat.readLater() + '|' + TsgDeep.get());
  }
}
