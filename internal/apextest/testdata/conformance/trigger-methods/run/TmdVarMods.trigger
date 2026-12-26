trigger TmdVarMods on Account (before insert) {
  if (Trigger.new[0].Name != 'varMods') return;
  private String a = 'a'; public String b = 'b'; public static final String C = 'c'; transient String d = 'd'; Trigger.new[0].Description = a + b + C + d;
}
