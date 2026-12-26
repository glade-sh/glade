trigger TmdBlocks on Account (before insert) {
  if (Trigger.new[0].Name != 'blocks') return;
  String rd(Integer n) { String o = ''; { String x = '1'; o += x; } { Integer x = 2; o += x; } if (n > 0) { String y = 'y'; o += y; } else { Integer y = 3; o += y; } while (n > 0) { n--; o += n; } do { o += 'd'; } while (false); return o; } Trigger.new[0].Description = rd(2) + rd(0);
}
