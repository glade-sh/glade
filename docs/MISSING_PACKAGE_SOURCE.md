# Working with missing package source

A local checkout can omit a dependency that is installed in a Salesforce org.
Glade loads the available project source and keeps missing dependencies in its
resolver report. A missing package input identifies the package name or managed
namespace and the configured path. A package alias alone provides no namespace
or symbol inventory.

Apex compilation still requires statically referenced types and members.
For a missing dependency that is declared in `sfdx-project.json` only, or that
has a managed namespace, the test runner excludes the invalid Apex compile unit
and its static dependents, then runs tests in the remaining units. A missing
declared dependency can add context to an unresolved reference. A missing
dependency with a managed namespace identifies the unavailable namespace in
files that reference it. An undeclared missing type retains the normal Apex
diagnostic. Dynamic lookup uses the symbols available to the runtime.

A `glade.yml` `dependencies` entry maps a package name to a path but gives no
namespace. When its source is missing, every test in the project is a compile
error with `dependency_missing`, as before. No native capture yet shows which
tests Salesforce runs in that case.

Glade does not change package path or sidecar version handling for partial
projects. Shapes with no native capture keep their existing behaviour and are
listed in `docs/corpus/pkg-deps-capture-requests.tsv`.
