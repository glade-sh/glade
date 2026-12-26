trigger TmdRetDate on Account (before insert) {
  if (Trigger.new[0].Name != 'retDate') return;
  Date d() { return Date.newInstance(2020, 1, 31); } Trigger.new[0].Description = '' + d().addMonths(1).format() + d().year();
}
