#!/usr/bin/env python3
"""Build a read-only checkout with the deployment oracle enabled."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile


CHECK_MARKER = '\tresult = withProjectSourceWarnings(result, p)'
DEPLOY_HOOK = '''	if os.Getenv("GLADE_ORACLE_DEPLOY_CHECK") == "1" && result.HasErrors() {
		diags, err := apextest.OracleDeploymentDiagnostics(index, &buildArtifacts, result.Diagnostics)
		if err != nil {
			return sema.Result{}, err
		}
		result.Summary.Diagnostics += len(diags) - len(result.Diagnostics)
		result.Diagnostics = diags
	}
'''


def build(checkout, binary):
    checkout = checkout.resolve()
    binary = binary.resolve()
    binary.parent.mkdir(parents=True, exist_ok=True)
    cli = checkout / 'internal/gladecli/cli.go'
    source = cli.read_text(encoding='utf-8')
    if source.count(CHECK_MARKER) != 1:
        raise ValueError('candidate changed at the oracle deployment hook')
    with tempfile.TemporaryDirectory(prefix='oracle-deploy-build-', dir=binary.parent) as tmp:
        work = Path(tmp)
        cli_copy = work / 'cli.go'
        cli_copy.write_text(source.replace(CHECK_MARKER, DEPLOY_HOOK + CHECK_MARKER), encoding='utf-8')
        deployment = work / 'oracle_deployment.go'
        declaration = Path(__file__).resolve().parent / 'overlay/deployment.go.txt'
        deployment.write_bytes(declaration.read_bytes())
        subprocess.run(['gofmt', '-w', cli_copy, deployment], check=True)
        overlay = work / 'overlay.json'
        overlay.write_text(json.dumps({'Replace': {
            str(cli): str(cli_copy),
            str(checkout / 'internal/apextest/oracle_deployment.go'): str(deployment),
        }}), encoding='utf-8')
        env = dict(os.environ, CGO_ENABLED='1', GOWORK='off')
        env.setdefault('GOMAXPROCS', '1')
        temporary_binary = work / 'glade'
        subprocess.run(['go', 'build', '-buildvcs=false', '-overlay', overlay,
                        '-o', temporary_binary, './cmd/glade'],
                       cwd=checkout, check=True, env=env)
        temporary_binary.replace(binary)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('checkout', type=Path)
    parser.add_argument('--out', type=Path, required=True)
    args = parser.parse_args()
    build(args.checkout, args.out)
