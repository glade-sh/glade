public class DaMethods {
  public static void run() {
    Zed__c z;
    z.addError('x');
    z.Name.addError('x');
    z.Name.length();
    z.nope();
    z.get('Name');
    String.valueOf(z.Name);
    String.valueOf(z).length();
    JSON.serialize(z.Parent__r);
    z.Kids__r.size();
    z.clone(false, true).Name = 'c';
    nope(z);
    nope(z.Id);
    Math.nope(z);
  }
}
