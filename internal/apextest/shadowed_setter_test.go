package apextest

import "testing"

func TestWriteThroughParameterShadowingField(t *testing.T) {
	checkApexStatements(t, "68.0", map[string]string{
		"SnapshotBox": `public class SnapshotBox {
			public String Name { get; private set; }
			public SnapshotBox() { Name = 'original'; }
		}`,
		"Caller": `public class Caller {
			public SnapshotBox row = new SnapshotBox();
			public void write(Account row) { row.Name = 'changed'; }
		}`,
	}, nil, `
		Caller writer = new Caller();
		Account target = new Account();
		writer.write(target);
		System.assertEquals('changed', target.Name);
		System.assertEquals('original', writer.row.Name);
	`)
}
