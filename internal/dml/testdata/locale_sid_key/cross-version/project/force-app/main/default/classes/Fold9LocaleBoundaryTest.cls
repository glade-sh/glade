@IsTest
public class Fold9LocaleBoundaryTest {
    @IsTest static void observesFinalizer() {
        Test.startTest();
        System.enqueueJob(new Fold9LocaleQueue());
        Test.stopTest();
        List<String> observations = new List<String>();
        for (Account marker : [SELECT Name FROM Account ORDER BY Name]) {
            observations.add(marker.Name);
        }
        System.assert(false, 'FOLD9TEST|' + String.join(observations, ','));
    }
}
