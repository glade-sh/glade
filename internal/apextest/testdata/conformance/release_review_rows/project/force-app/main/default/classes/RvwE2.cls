@IsTest
public class RvwE2 {
    @IsTest static void run() {
        Contact r = new Contact(LastName = 'x');
        insert r;
        System.assert(false, 'OBS description=' + [SELECT Description FROM Contact WHERE Id = :r.Id].Description);
    }
}
