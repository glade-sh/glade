@IsTest
public class RvwE1 {
    @IsTest static void run() {
        Account r = new Account(Name = 'x');
        insert r;
        System.assert(false, 'OBS description=' + [SELECT Description FROM Account WHERE Id = :r.Id].Description);
    }
}
