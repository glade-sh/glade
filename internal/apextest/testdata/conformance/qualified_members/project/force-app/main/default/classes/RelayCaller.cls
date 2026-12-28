public class RelayCaller extends RelayRoot {
    public String instanceCall() { return RelayService.run(); }
    public static String staticCall() { return RelayService.run(); }
    public String write() {
        Integer before = RelayService.total;
        RelayService.total = 2;
        RelayService.total++;
        RelayService.total += 3;
        return before + ',' + RelayService.total;
    }
}
