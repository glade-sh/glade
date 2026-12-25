public class FinPlaces {
    public FinPlaces() { }
    public FinPlaces(String text) { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail(text); } finally { FinRun.add('finally'); } }
    public String property { get { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); } return 'wrong'; } }
    public void method() { try { fails('first'); } catch (Exception e) { FinRun.add('catch'); this.fails('second'); } finally { FinRun.add('finally'); } }
    public void fails(String text) { FinRun.fail(text); }
    public class Part { public void method() { try { FinRun.fail('first'); } catch (Exception e) { FinRun.add('catch'); FinRun.fail('second'); } finally { FinRun.add('finally'); } } }
    public static void inConstructor() { Object o = new FinPlaces('second'); }
    public static void inGetter() { String s = new FinPlaces().property; }
    public static void inInstance() { new FinPlaces().method(); }
    public static void inPart() { new Part().method(); }
}
