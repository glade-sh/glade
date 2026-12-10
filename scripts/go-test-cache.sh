# Sourced in the go test launch directory, before the test changes to its
# package directory. Only a relative GOENV needs the launch directory.
if [[ -z "${GOCACHE:-}" && -n "${GOENV:-}" && "${GOENV}" != off && "${GOENV}" != /* ]]; then
	if command -v python3 >/dev/null; then
		GOCACHE="$(GOTOOLCHAIN=local python3 -c '
import subprocess, sys
try:
    sys.stdout.buffer.write(subprocess.check_output(["go", "env", "GOCACHE"], timeout=1))
except (OSError, subprocess.SubprocessError):
    pass
')" || GOCACHE=""
	fi
	if [[ -n "${GOCACHE:-}" ]]; then
		export GOCACHE
	else
		# Let the standalone guard retry the config from the launch directory.
		case "${OSTYPE}" in
			msys*|cygwin*) GOENV="$(cygpath -aw "${GOENV}")" ;;
			*) GOENV="$(pwd -P)/${GOENV}" ;;
		esac
		export GOENV
	fi
fi
