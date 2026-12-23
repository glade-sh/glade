@IsTest
public without sharing class TerritoryRelay {
    public interface Action {
        void save();
    }

    public static void relay(Action task) {
        task.save();
    }
}
