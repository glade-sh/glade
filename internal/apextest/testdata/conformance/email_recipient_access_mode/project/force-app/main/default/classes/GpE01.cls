@IsTest private class GpE01 {

  @IsTest static void probe() {
    Contact good = new Contact(LastName = 'Gp', Email = 'gp-good@example.invalid'); insert good;

    String s;
    try { EmailMessage m = new EmailMessage(Subject = 'gp', ToAddress = good.Email, ToIds = new String[]{String.valueOf(good.Id)}, Status = '3', FromAddress = 'from@example.invalid'); s = Gp.sr(new List<Database.SaveResult>{Database.insert(m, true, AccessLevel.USER_MODE)}); } catch (Exception e) { s = Gp.ex(e); }
    Gp.fin(s);
  }
}
