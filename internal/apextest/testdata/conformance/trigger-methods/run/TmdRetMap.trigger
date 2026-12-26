trigger TmdRetMap on Account (before insert) {
  if (Trigger.new[0].Name != 'retMap') return;
  Map<String, Integer> m() { return new Map<String, Integer>{ 'a' => 1 }; } Trigger.new[0].Description = '' + m().get('a') + m().size();
}
