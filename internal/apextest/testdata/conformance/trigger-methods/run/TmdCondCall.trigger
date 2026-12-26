trigger TmdCondCall on Account (before insert) {
  if (Trigger.new[0].Name != 'condCall') return;
  Boolean yes() { return true; } String o = yes() ? 'y' : 'n'; if (yes() && !yes()) { o += 'bad'; } else if (yes()) { o += 'ok'; } while (yes()) { o += 'w'; break; } Trigger.new[0].Description = o;
}
