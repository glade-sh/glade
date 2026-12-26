trigger TmdParamListNew on Account (before insert) {
  if (Trigger.new[0].Name != 'paramListNew') return;
  void add(List<String> l) { l.add('a'); l = new List<String>(); l.add('b'); } List<String> keep = new List<String>(); add(keep); Trigger.new[0].Description = '' + keep;
}
