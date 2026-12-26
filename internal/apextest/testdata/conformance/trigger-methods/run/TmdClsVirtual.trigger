trigger TmdClsVirtual on Account (before insert) {
  if (Trigger.new[0].Name != 'clsVirtual') return;
  public virtual class Base { public virtual String me() { return 'base'; } } public class Kid extends Base { public override String me() { return 'kid' + super.me(); } } Base b = new Kid(); Trigger.new[0].Description = b.me() + (b instanceof Kid);
}
