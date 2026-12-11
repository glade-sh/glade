#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
export CGO_ENABLED=1
export GOMAXPROCS="${GOMAXPROCS:-1}"

mode="${1:-}"
if [[ "$mode" != "missing" && "$mode" != "installed" ]]; then
    echo "Usage: scripts/ci-dataweave.sh {missing|installed}" >&2
    exit 2
fi

evidence="${GLADE_DATAWEAVE_CI_ARTIFACTS:-ci-artifacts/dataweave}/$mode"
mkdir -p "$evidence"
test_root="$(mktemp -d)"
trap 'rm -rf "$test_root"' EXIT
export GLADE_HOME="$test_root/glade-home"
unset GLADE_ROOT

run_required() {
    local package="$1"
    shift
    local pattern
    local expected
    local events="$evidence/${package##*/}.json"
    pattern="$(IFS='|'; echo "$*")"
    expected="$(printf '%s\n' "$@" | jq -R . | jq -cs .)"
    if ! go test -count=1 -timeout=0 -json "$package" -run "^($pattern)\$" >"$events"; then
        cat "$events"
        return 1
    fi
    if ! jq -se --argjson expected "$expected" '
        all(.[]; .Action != "skip" and .Action != "fail")
        and ([.[] | select(.Action == "pass" and (.Test // "" | test("^Test[^/]+$"))) | .Test] | sort)
            == ($expected | sort)
    ' "$events" >/dev/null; then
        echo "Required DataWeave tests missing, failed, or skipped in $package" >&2
        cat "$events"
        return 1
    fi
    printf 'Passed DataWeave tests in %s: %s\n' "$package" "$*"
}

if [[ "$mode" == "missing" ]]; then
    unset GLADE_DATAWEAVE_TEST_EXECUTABLE GLADE_DATAWEAVE_APEX_TEST_HOME
    run_required ./internal/gladehome TestDataWeaveLocationAndMissingInstallation
    run_required ./internal/gladecli \
        TestDataWeaveToolchainCLIExplicitComponent \
        TestDataWeaveToolchainCLIOptionalForCheckTestAndExec \
        TestDataWeaveToolchainEngineFlagPreservesJSONOnMissingValue \
        TestCommandJSONRuntimeErrorsReadTrailingOption
    run_required ./internal/vm \
        TestDataWeaveUnavailableReportsUnsupported \
        TestDataWeaveExecutionErrorGuidance \
        TestDataWeaveDynamicNamespaceVisibility \
        TestDataWeaveGeneratedNamespaceBinding \
        TestDataWeaveGetterNativeInputConversion
    run_required ./internal/apextest \
        TestRunDataWeaveScriptHandleDisplaysResourceName \
        TestDataWeaveResourceNamespaceCompile \
        TestRunC5LegacyRejected
    exit 0
fi

export GLADE_DATAWEAVE_TEST_EXECUTABLE="$test_root/glade-dataweave"
CGO_ENABLED=0 go build -o "$GLADE_DATAWEAVE_TEST_EXECUTABLE" ./cmd/glade-dataweave
"$GLADE_DATAWEAVE_TEST_EXECUTABLE" --version | tee "$evidence/helper-version.txt"
if [[ "$(cat "$evidence/helper-version.txt")" != "glade-dataweave go-2" ]]; then
    echo "Unexpected DataWeave helper version" >&2
    exit 1
fi
go build -o "$test_root/glade" ./cmd/glade
"$test_root/glade" toolchain install dataweave --engine-from "$GLADE_DATAWEAVE_TEST_EXECUTABLE" --json | tee "$evidence/install.json"
"$test_root/glade" toolchain status dataweave --json | tee "$evidence/status.json"
jq -se 'length == 2 and .[0] == .[1] and .[1].ok and .[1].engineVersion == "go-2"' \
    "$evidence/install.json" "$evidence/status.json" >/dev/null

# The existing runner and C5 fixture files consume the installed home.
export GLADE_DATAWEAVE_APEX_TEST_HOME="$GLADE_HOME"

failed=0
run_required ./internal/dataweave \
    TestNativeEngineVersion \
    TestEngineAndHostErrorMessages \
    TestIsolatedEnvironment \
    TestRuntimeExecutableIntegrity \
    TestRuntimeExecuteRejectsUnconfiguredAndUnverifiedToolchains \
    TestRuntimeSubprocessProtocol \
    TestRuntimeSubprocessFailures \
    TestProtocolPreservesSourceVersionAndDecimal \
    TestTypedExtendedProtocolRoundTrip \
    TestTypedProtocolRejectsAmbiguousOrUnboundedValues \
    TestProjectModuleIdentityAndValidation \
    TestNativeEngineSourceAndDenials \
    TestNativeEngineResourceLanguageLevel \
    TestNativeEngineTypedApexInputsAndOutput \
    TestNativeEngineExtendedTypedValues \
    TestNativeEngineUnprovedJavaOutputIsHostError \
    TestNativeEngineExplicitProjectModules \
    TestNativeEngineQueryRelationshipWriterBoundary || failed=1
run_required ./internal/dataweave/dwgo \
    TestProjectStyleTransforms \
    TestUnknownOutputFormatDiagnostic \
    TestTextAndMultipartFormatsThroughSource \
    TestEngineLimitsResourceSource \
    TestInterpolationThroughExecute \
    TestNumericStringCoercionFormat \
    TestNumericStringCoercionFormatDiagnostics \
    TestSequenceSource \
    TestSequenceErrors \
    TestSequenceMetadataDeclarationLanguageLevel || failed=1
run_required ./internal/gladehome \
    TestDataWeaveInstallPinsSeparateCopy \
    TestDataWeaveManagedReleaseBinding \
    TestDataWeaveReleaseDownloadVerifiesBeforeInstallation \
    TestDataWeaveReleaseRedirectAuthority \
    TestDataWeaveRejectsUnsafeFiles \
    TestDataWeaveRejectsWrongManifestGeneration || failed=1
run_required ./internal/gladecli TestDataWeaveToolchainCLIInstalledJSON || failed=1
run_required ./internal/vm \
    TestExecDataWeaveScriptResultCarriers \
    TestNestedSOQLAPIVersion66 \
    TestNestedSOQLAPIVersion65ThrowsDataWeaveScriptException \
    TestExecDataWeaveScriptErrorThrowsScriptException \
    TestExecDataWeaveExcelOutputErrorThrowsScriptException \
    TestExecDataWeaveMultipleInputsReturnsXMLString \
    TestExecDataWeaveJsonDateFormatPreservesRecipeFieldOrder \
    TestExecDataWeaveRecipeConversionsReturnStructuredValues \
    TestDataWeaveRejectedOverloadIsUncatchable || failed=1
run_required ./internal/apextest \
    TestRunDataWeaveScriptResourceExecutesRuntimeStub \
    TestRunDataWeaveTypedAdmitted \
    TestRunDataWeaveSourceSourceNames \
    TestRunDataWeaveSourceChangedSource \
    TestRunDataWeaveSourceBuiltinImports \
    TestRunDataWeaveSourceRestrictedWordsInLiterals \
    TestRunDataWeaveSourceLocalFunctionShadow \
    TestRunDataWeaveSourceReadURLDeadBranch \
    TestRunDataWeaveSourceEnvironmentDeadBranch \
    TestRunDataWeaveSourceReadURLAlias \
    TestRunDataWeaveSourceEnvironmentAlias \
    TestRunDataWeaveSourceProjectModule \
    TestRunDataWeaveTypedCsvVersionMatrix \
    TestDataWeaveCollectionIdentityNativeConformance \
    TestRunDataWeaveLargeBlob \
    TestRunDataWeaveResourceNamespaceVisibility \
    TestRunC5LegacyAdmitted \
    TestRunC5QueryProvenanceAdmitted \
    TestRunC5BulkTypedProof || failed=1
exit "$failed"
