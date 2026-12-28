public class EvalCold {
    static { EvalState.trail+='init;'; EvalState.text='new'; }
    public static Integer startAt { get { EvalState.trail+='startAt;'; return 0; } }
}
