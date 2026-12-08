public class HandledErrorBatch implements Database.Batchable<Integer> {
    public class HandledJobException extends Exception {}

    private Integer items;
    private Integer headroom;
    private Boolean distinctPayloads;

    public HandledErrorBatch(Integer items, Integer headroom) {
        this.items = items;
        this.headroom = headroom;
    }

    public HandledErrorBatch(Boolean distinctPayloads) {
        this.distinctPayloads = distinctPayloads;
    }

    public HandledErrorBatch(Boolean distinctPayloads, Integer headroom) {
        this.distinctPayloads = distinctPayloads;
        this.headroom = headroom;
    }

    public Iterable<Integer> start(Database.BatchableContext context) {
        return new List<Integer>{1};
    }

    public void execute(Database.BatchableContext context, List<Integer> scope) {
        try {
            throw new HandledJobException('ordinary');
        } catch (HandledJobException problem) {
            if (distinctPayloads == null) {
                recordError(problem);
            } else {
                recordPayloads(problem);
            }
        }
    }

    private void recordError(Exception problem) {
        Integer baseline = Limits.getHeapSize();
        List<String> scratch = new List<String>();
        for (Integer i = 0; i < items; i++) {
            scratch.add(String.valueOf(i));
        }
        Integer used = Limits.getHeapSize();
        Integer threshold = baseline + headroom;
        Boolean exceeded = used > threshold;
        insert new Account(
            Name = 'Handled error heap probe',
            Description = problem.getMessage() + '|' + baseline + '|' + used +
                '|' + Limits.getLimitHeapSize() + '|' + scratch.size() +
                '|' + threshold + '|' + exceeded
        );
    }

    private void recordPayloads(Exception problem) {
        String payload = problem.getMessage().repeat(73);
        Integer baseline = Limits.getHeapSize();
        List<String> scratch = new List<String>();
        for (Integer i = 0; i < 32; i++) {
            scratch.add(distinctPayloads ? payload + i : payload);
        }
        Integer used = Limits.getHeapSize();
        Integer threshold = baseline + (headroom == null ? 8192 : headroom);
        Boolean exceeded = used > threshold;
        insert new Account(
            Name = 'Handled error heap probe',
            Description = problem.getMessage() + '|' + baseline + '|' + used +
                '|' + Limits.getLimitHeapSize() + '|' + scratch.size() +
                '|' + threshold + '|' + exceeded
        );
    }

    public void finish(Database.BatchableContext context) {}
}
