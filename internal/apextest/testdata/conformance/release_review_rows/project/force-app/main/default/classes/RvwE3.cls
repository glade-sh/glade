@IsTest
public class RvwE3 {
    @IsTest static void run() {
        Opportunity r = new Opportunity(Name = 'x', StageName = 'Prospecting', CloseDate = Date.newInstance(2030, 1, 1));
        insert r;
        System.assert(false, 'OBS description=' + [SELECT Description FROM Opportunity WHERE Id = :r.Id].Description);
    }
}
