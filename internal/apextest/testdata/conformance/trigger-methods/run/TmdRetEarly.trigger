trigger TmdRetEarly on Account (before insert) {
  if (Trigger.new[0].Name != 'retEarly') return;
  String sign(Integer n) { if (n < 0) return 'neg'; if (n == 0) { return 'zero'; } for (Integer i = 0; i < 9; i++) { if (i == n) return 'i' + i; } return 'big'; } Trigger.new[0].Description = sign(-1) + sign(0) + sign(3) + sign(20);
}
