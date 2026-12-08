#!/usr/bin/env bash
# Run the Salesforce capture driver privately and export the family's public facts.
set -euo pipefail

if (( $# < 5 )); then
    echo "usage: capture-run.sh PRIVATE_DIR DRIVER CASE_MODULE.py TARGET API [API ...]" >&2
    exit 2
fi
private_dir=$(cd -- "$1" && pwd -P)
driver=$2
case_module=$3
target=$4
shift 4

if [[ $case_module != *.py || ! -f $case_module || ! -r $case_module ]]; then
    echo "Supply a readable Python case module (.py) for the capture driver." >&2
    exit 2
fi

here=$(cd -- "$(dirname -- "$0")" && pwd -P)
repo=$(git -C "$here" rev-parse --show-toplevel)
case "$private_dir/" in
    "$repo/"*) echo "Choose a private capture directory outside the repository." >&2; exit 2 ;;
esac

for api in "$@"; do
    if [[ ! $api =~ ^[1-9][0-9]{0,2}\.0$ ]]; then
        echo "Invalid Salesforce API version." >&2
        exit 2
    fi
done
for api in "$@"; do
    run_dir=$(mktemp -d "$private_dir/api-$api-XXXXXXXX")
    python3 "$driver" org "$case_module" "$run_dir" "$target" "$api" >"$run_dir/driver.log" 2>&1
    python3 "$repo/scripts/write-native-run.py" "$run_dir" --from-run "$run_dir/ORG-RUN.txt"
done
