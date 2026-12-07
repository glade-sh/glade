public without sharing class __SWEEP_HELPER__Caller {
  public static String viaCallee() {
    return String.valueOf(new __SWEEP_HELPER__Callee().count());
  }
}
