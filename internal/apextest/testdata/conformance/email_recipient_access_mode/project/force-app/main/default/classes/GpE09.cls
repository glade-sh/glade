@IsTest private class GpE09 {

  @IsTest static void probe() {
    Contact good = new Contact(LastName = 'Gp', Email = 'gp-good@example.invalid'); insert good;

    String s;
    try { EmailMessage m = new EmailMessage(Subject = 'gp', ToAddress = good.Email, ToIds = new String[]{String.valueOf(good.Id)}, Status = '3', FromAddress = 'from@example.invalid'); s = Gp.ur(new List<Database.UpsertResult>{Database.upsert(m, false)}); } catch (Exception e) { s = Gp.ex(e); }
    Gp.fin(s);
  }
}
