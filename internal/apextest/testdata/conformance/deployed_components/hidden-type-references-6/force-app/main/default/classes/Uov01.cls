public class Uov01 {
    public void take(Object o) {}
    public void run() {
        UovHost.Hid w;
        switch on w {
            when null { take(nope); }
            when else { Integer i = 'a'; take(w); nope2(); }
        }
        take(nope3);
    }
    public void enums() {
        UovHost.HidEnum e;
        switch on e { when A { take(nope); } when Bad { take(e); } }
        switch on UovHost.makeEnum() { when A { take(nope); } when Bad { take(1); } }
    }
}
