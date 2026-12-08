public class PlainOverride extends CartExtension.CartCalculateExecutorMock {
 public static Integer count=0;
 public override void calculate(CartExtension.CartCalculateOrchestratorRequest r){count++;}
}
