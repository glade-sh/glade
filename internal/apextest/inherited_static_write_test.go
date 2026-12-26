package apextest

import "testing"

func TestInheritedStaticWritesFollowReads(t *testing.T) {
	classes := map[string]string{
		"Config": `public class Config { public static Integer n = 0; }`,
		"Box":    `public class Box { public Integer n = 40; }`,
		"Sub":    `public class Sub extends Base { public Box config = new Box(); }`,
		"Base": `public virtual class Base {
            public Integer run() {
                Config.n = 1;
                System.assertEquals(1, Config.n);
                Config.n += 3;
                System.assertEquals(4, Config.n);
                Config.n++;
                System.assertEquals(5, Config.n);
                --Config.n;
                return Config.n;
            }
        }`,
	}
	checkApexStatements(t, "62.0", classes, nil, `
        Sub s = new Sub();
        System.assertEquals(4, s.run());
        System.assertEquals(40, s.config.n);
        System.assertEquals(4, Config.n);
    `)
}
